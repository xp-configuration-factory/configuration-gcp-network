package main

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/crossplane/function-sdk-go/logging"
	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/resource"
)

func xrJSON(params string) string {
	return `{"apiVersion":"gcp.platform.upbound.io/v1alpha1","kind":"Network","metadata":{"name":"n","namespace":"default"},"spec":{"parameters":` + params + `}}`
}

func run(t *testing.T, xr string) *fnv1.RunFunctionResponse {
	t.Helper()
	req := &fnv1.RunFunctionRequest{
		Observed: &fnv1.State{Composite: &fnv1.Resource{Resource: resource.MustStructJSON(xr)}},
	}
	rsp, err := (&Function{log: logging.NewNopLogger()}).RunFunction(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	return rsp
}

func fatals(rsp *fnv1.RunFunctionResponse) []string {
	var msgs []string
	for _, r := range rsp.GetResults() {
		if r.GetSeverity() == fnv1.Severity_SEVERITY_FATAL {
			msgs = append(msgs, r.GetMessage())
		}
	}
	return msgs
}

func desired(t *testing.T, rsp *fnv1.RunFunctionResponse, name string) map[string]any {
	t.Helper()
	r, ok := rsp.GetDesired().GetResources()[name]
	if !ok {
		t.Fatalf("%s: not composed", name)
	}
	return r.GetResource().AsMap()
}

func TestRunFunction(t *testing.T) {
	cases := map[string]struct {
		params       string
		wantNetMeta  map[string]any
		wantSubMeta  map[string]any
		wantConfig   map[string]any
		wantPolicies []any
	}{
		"Minimal": {
			params:       `{"id":"net","region":"us-west2"}`,
			wantNetMeta:  map[string]any{"name": "net", "labels": map[string]any{networkIDLabel: "net"}},
			wantSubMeta:  map[string]any{"name": "net-subnetwork", "labels": map[string]any{networkIDLabel: "net"}},
			wantPolicies: []any{"*"},
		},
		"ProviderConfigAndPolicies": {
			params:       `{"id":"net","region":"us-west2","providerConfigName":"other","managementPolicies":["Observe"]}`,
			wantNetMeta:  map[string]any{"name": "net", "labels": map[string]any{networkIDLabel: "net"}},
			wantSubMeta:  map[string]any{"name": "net-subnetwork", "labels": map[string]any{networkIDLabel: "net"}},
			wantConfig:   map[string]any{"kind": "ProviderConfig", "name": "other"},
			wantPolicies: []any{"Observe"},
		},
		"ExternalNames": {
			params: `{"id":"net","region":"us-west2","externalNames":{"network":"adopted-network","subnetwork":"adopted-subnetwork"}}`,
			wantNetMeta: map[string]any{
				"name": "net", "labels": map[string]any{networkIDLabel: "net"},
				"annotations": map[string]any{externalNameAnnKey: "adopted-network"},
			},
			wantSubMeta: map[string]any{
				"name": "net-subnetwork", "labels": map[string]any{networkIDLabel: "net"},
				"annotations": map[string]any{externalNameAnnKey: "adopted-subnetwork"},
			},
			wantPolicies: []any{"*"},
		},
		"AdoptedSubnetworkMayHaveLongDerivedName": {
			params: `{"id":"abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyz-abcdef","region":"r","externalNames":{"subnetwork":"ok"}}`,
			wantNetMeta: map[string]any{
				"name": "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyz-abcdef", "labels": map[string]any{networkIDLabel: "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyz-abcdef"},
			},
			wantSubMeta: map[string]any{
				"name": "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyz-abcdef-subnetwork", "labels": map[string]any{networkIDLabel: "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyz-abcdef"},
				"annotations": map[string]any{externalNameAnnKey: "ok"},
			},
			wantPolicies: []any{"*"},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rsp := run(t, xrJSON(tc.params))
			if f := fatals(rsp); len(f) != 0 {
				t.Fatalf("fatal results: %q", f)
			}
			var got []string
			for n := range rsp.GetDesired().GetResources() {
				got = append(got, n)
			}
			slices.Sort(got)
			if !slices.Equal(got, []string{"network", "subnetwork"}) {
				t.Fatalf("desired resources: got %v", got)
			}
			if len(rsp.GetDesired().GetComposite().GetResource().AsMap()) != 0 {
				t.Errorf("the XR got desired state: %v", rsp.GetDesired().GetComposite())
			}
			if len(rsp.GetConditions()) != 0 {
				t.Errorf("conditions set: %v", rsp.GetConditions())
			}

			wantNet := map[string]any{
				"apiVersion": "compute.gcp.m.upbound.io/v1beta1",
				"kind":       "Network",
				"metadata":   tc.wantNetMeta,
				"spec": map[string]any{
					"forProvider":        map[string]any{"autoCreateSubnetworks": false, "routingMode": "REGIONAL"},
					"managementPolicies": tc.wantPolicies,
				},
			}
			wantSub := map[string]any{
				"apiVersion": "compute.gcp.m.upbound.io/v1beta1",
				"kind":       "Subnetwork",
				"metadata":   tc.wantSubMeta,
				"spec": map[string]any{
					"forProvider": map[string]any{
						"ipCidrRange":           "172.16.0.0/16",
						"region":                regionOf(tc.params),
						"networkSelector":       map[string]any{"matchControllerRef": true},
						"privateIpGoogleAccess": true,
						"secondaryIpRange": []any{
							map[string]any{"ipCidrRange": "10.200.0.0/14", "rangeName": "pods"},
							map[string]any{"ipCidrRange": "10.204.0.0/16", "rangeName": "services"},
						},
					},
					"managementPolicies": tc.wantPolicies,
				},
			}
			if tc.wantConfig != nil {
				wantNet["spec"].(map[string]any)["providerConfigRef"] = tc.wantConfig
				wantSub["spec"].(map[string]any)["providerConfigRef"] = tc.wantConfig
			}
			if diff := cmp.Diff(wantNet, desired(t, rsp, "network")); diff != "" {
				t.Errorf("network (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(wantSub, desired(t, rsp, "subnetwork")); diff != "" {
				t.Errorf("subnetwork (-want +got):\n%s", diff)
			}
		})
	}
}

func regionOf(params string) string {
	if strings.Contains(params, `"region":"us-west2"`) {
		return "us-west2"
	}
	return "r"
}

func TestRunFunctionFatal(t *testing.T) {
	long := "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyz-abcdefg" // 60 chars: network ok, subnetwork too long
	cases := map[string]struct {
		params string
		want   string
	}{
		"UnknownExternalName": {
			params: `{"id":"net","region":"r","externalNames":{"bogus":"x"}}`,
			want:   "spec.parameters.externalNames has unknown key(s) ['bogus']; valid keys for this Network are ['network', 'subnetwork']",
		},
		"EmptyExternalName": {
			params: `{"id":"net","region":"r","externalNames":{"network":""}}`,
			want:   "spec.parameters.externalNames has an empty value for key(s) ['network']; an empty external-name adopts nothing and drops back to the generated resource name, so omit the key instead",
		},
		"InvalidNetworkName": {
			params: `{"id":"Net_1","region":"r"}`,
			want:   "spec.parameters.id yields network name 'Net_1', which is not a valid compute network name; a name is at most 63 characters, lowercase letters, numbers and hyphens, starts with a letter and ends with a letter or number, so adjust spec.parameters.id",
		},
		"InvalidAdoptedNetworkName": {
			params: `{"id":"net","region":"r","externalNames":{"network":"Bad"}}`,
			want:   "spec.parameters.id yields network name 'Bad', which is not a valid compute network name; a name is at most 63 characters, lowercase letters, numbers and hyphens, starts with a letter and ends with a letter or number, so adjust spec.parameters.id",
		},
		"SubnetworkNameTooLong": {
			params: `{"id":"` + long + `","region":"r"}`,
			want:   "spec.parameters.id yields derived name(s) ['" + long + "-subnetwork'], which are not valid subnetwork names; the subnetwork is named '{id}-subnetwork' and a name is at most 63 characters, lowercase letters, numbers and hyphens, starting with a letter and ending with a letter or number, so keep spec.parameters.id at 52 characters or fewer",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rsp := run(t, xrJSON(tc.params))
			if got := fatals(rsp); len(got) != 1 || got[0] != tc.want {
				t.Errorf("fatal results: want [%s], got %q", tc.want, got)
			}
			if n := len(rsp.GetDesired().GetResources()); n != 0 {
				t.Errorf("desired resources: want none, got %d", n)
			}
		})
	}
}
