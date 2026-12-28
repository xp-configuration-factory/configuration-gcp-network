// Package main generates the E2ETest for the Network composition: apply a Network, wait for Ready, delete
// everything. The ProviderConfig authenticates by workload identity federation; the output holds no secret.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"k8s.io/utils/ptr"
	"sigs.k8s.io/yaml"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
	gcpv1beta1 "dev.upbound.io/models/io/upbound/m/gcp/v1beta1"
	platformgcpv1alpha1 "dev.upbound.io/models/io/upbound/platform/gcp/v1alpha1"
)

func main() {
	// Switches off the default policy, which activates every type: the Network
	// becomes Ready only if the package's own policy activates all it composes.
	initResources := resourcesToItems[metav1alpha1.E2ETestSpecInitResourcesItem](
		map[string]any{
			"apiVersion": "apiextensions.crossplane.io/v1alpha1",
			"kind":       "ManagedResourceActivationPolicy",
			"metadata":   map[string]any{"name": "default"},
			"spec":       map[string]any{"activate": []string{""}},
		},
	)
	manifests := resourcesToItems[metav1alpha1.E2ETestSpecManifestsItem](
		platformgcpv1alpha1.Network{
			APIVersion: ptr.To(platformgcpv1alpha1.NetworkAPIVersiongcpPlatformUpboundIoV1Alpha1),
			Kind:       ptr.To(platformgcpv1alpha1.NetworkKindNetwork),
			Metadata: &metav1.ObjectMeta{
				Name:      ptr.To("configuration-gcp-network-e2e"),
				Namespace: ptr.To("default"),
			},
			Spec: &platformgcpv1alpha1.NetworkSpec{
				Parameters: &platformgcpv1alpha1.NetworkSpecParameters{
					ID: ptr.To("configuration-gcp-network-e2e"),
					ManagementPolicies: &[]platformgcpv1alpha1.NetworkSpecParametersManagementPoliciesItem{
						platformgcpv1alpha1.NetworkSpecParametersManagementPoliciesItemNetworkSpecParametersManagementPoliciesItem,
					},
					ProviderConfigName: ptr.To("default"),
					Region:             ptr.To("us-west2"),
				},
			},
		},
	)
	extraResources := resourcesToItems[metav1alpha1.E2ETestSpecExtraResourcesItem](
		gcpv1beta1.ProviderConfig{
			APIVersion: ptr.To(gcpv1beta1.ProviderConfigAPIVersiongcpMUpboundIoV1Beta1),
			Kind:       ptr.To(gcpv1beta1.ProviderConfigKindProviderConfig),
			Metadata: &metav1.ObjectMeta{
				Name:      ptr.To("default"),
				Namespace: ptr.To("default"),
			},
			Spec: &gcpv1beta1.ProviderConfigSpec{
				ProjectID: ptr.To("crossplane-playground"),
				Credentials: &gcpv1beta1.ProviderConfigSpecCredentials{
					Source: ptr.To(gcpv1beta1.ProviderConfigSpecCredentialsSourceUpbound),
					Upbound: &gcpv1beta1.ProviderConfigSpecCredentialsUpbound{
						Federation: &gcpv1beta1.ProviderConfigSpecCredentialsUpboundFederation{
							ProviderID:     ptr.To("projects/283222062215/locations/global/workloadIdentityPools/solutions-upbound-oidc-pool/providers/solutions-u5d-oidc-pool"),
							ServiceAccount: ptr.To("solutions-u5d-service-account@crossplane-playground.iam.gserviceaccount.com"),
						},
					},
				},
			},
		},
	)
	test := metav1alpha1.E2ETest{
		APIVersion: ptr.To(metav1alpha1.E2ETestAPIVersionmetaDevUpboundIoV1Alpha1),
		Kind:       ptr.To(metav1alpha1.E2ETestKindE2ETest),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To("e2e-test-network")},
		Spec: &metav1alpha1.E2ETestSpec{
			Crossplane: &metav1alpha1.E2ETestSpecCrossplane{
				AutoUpgrade: &metav1alpha1.E2ETestSpecCrossplaneAutoUpgrade{
					Channel: ptr.To(metav1alpha1.E2ETestSpecCrossplaneAutoUpgradeChannelNone),
				},
				State:   ptr.To(metav1alpha1.E2ETestSpecCrossplaneStateRunning),
				Version: ptr.To("2.5.0-up.2"),
			},
			CleanupTimeoutSeconds: ptr.To(600),
			SetupTimeoutSeconds:   ptr.To(600),
			DefaultConditions:     &[]string{"Ready"},
			InitResources:         &initResources,
			Manifests:             &manifests,
			ExtraResources:        &extraResources,
			SkipDelete:            ptr.To(false),
			TimeoutSeconds:        ptr.To(4500),
		},
	}
	out, err := yaml.Marshal(map[string]any{"items": []any{test}})
	if err != nil {
		fmt.Fprintf(os.Stderr, "encoding YAML: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(string(out))
}

func resourcesToItems[T any](resources ...any) []T {
	items := make([]T, 0, len(resources))
	for _, r := range resources {
		var item T
		bs, err := json.Marshal(r)
		if err == nil {
			err = json.Unmarshal(bs, &item)
		}
		if err != nil {
			panic(fmt.Sprintf("converting item: %v", err))
		}
		items = append(items, item)
	}
	return items
}
