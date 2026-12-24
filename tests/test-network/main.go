// Package main generates the composition tests for the Network composition.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"k8s.io/utils/ptr"
	"sigs.k8s.io/yaml"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
	computev1beta1 "dev.upbound.io/models/io/upbound/m/gcp/compute/v1beta1"
	platformgcpv1alpha1 "dev.upbound.io/models/io/upbound/platform/gcp/v1alpha1"
)

const (
	compositionPath = "apis/networks/composition.yaml"
	xrdPath         = "apis/networks/definition.yaml"
	exampleXRPath   = "examples/network-xr.yaml"

	crnAnnotation          = "crossplane.io/composition-resource-name"
	externalNameAnnotation = "crossplane.io/external-name"
)

func main() {
	tests := []metav1alpha1.CompositionTest{
		// The shipped example XR, with every composed field the function sets.
		{
			APIVersion: ptr.To(metav1alpha1.CompositionTestAPIVersionmetaDevUpboundIoV1Alpha1),
			Kind:       ptr.To(metav1alpha1.CompositionTestKindCompositionTest),
			Metadata:   &metav1.ObjectMeta{Name: ptr.To("test-network")},
			Spec: &metav1alpha1.CompositionTestSpec{
				AssertResources: ptr.To(resourcesToItems[metav1alpha1.CompositionTestSpecAssertResourcesItem](
					platformgcpv1alpha1.Network{
						APIVersion: ptr.To(platformgcpv1alpha1.NetworkAPIVersiongcpPlatformUpboundIoV1Alpha1),
						Kind:       ptr.To(platformgcpv1alpha1.NetworkKindNetwork),
						Metadata:   &metav1.ObjectMeta{Name: ptr.To("ref-gcp-network")},
						Spec: &platformgcpv1alpha1.NetworkSpec{
							Parameters: &platformgcpv1alpha1.NetworkSpecParameters{
								ID:                 ptr.To("ref-gcp-network-from-xr"),
								ManagementPolicies: managementPolicies(),
								ProviderConfigName: ptr.To("default"),
								Region:             ptr.To("us-west2"),
							},
						},
					},
					computev1beta1.Network{
						APIVersion: ptr.To(computev1beta1.NetworkAPIVersioncomputeGcpMUpboundIoV1Beta1),
						Kind:       ptr.To(computev1beta1.NetworkKindNetwork),
						Metadata: &metav1.ObjectMeta{
							Annotations: &map[string]string{crnAnnotation: "network"},
							Labels: &map[string]string{
								"crossplane.io/composite":                     "ref-gcp-network",
								"networks.gcp.platform.upbound.io/network-id": "ref-gcp-network-from-xr",
							},
							Name: ptr.To("ref-gcp-network-from-xr"),
						},
						Spec: &computev1beta1.NetworkSpec{
							ForProvider: &computev1beta1.NetworkSpecForProvider{
								AutoCreateSubnetworks: ptr.To(false),
								RoutingMode:           ptr.To("REGIONAL"),
							},
							ManagementPolicies: &[]computev1beta1.NetworkSpecManagementPoliciesItem{
								computev1beta1.NetworkSpecManagementPoliciesItemNetworkSpecManagementPoliciesItem,
							},
							ProviderConfigRef: &computev1beta1.NetworkSpecProviderConfigRef{
								Kind: ptr.To("ProviderConfig"),
								Name: ptr.To("default"),
							},
						},
					},
					computev1beta1.Subnetwork{
						APIVersion: ptr.To(computev1beta1.SubnetworkAPIVersioncomputeGcpMUpboundIoV1Beta1),
						Kind:       ptr.To(computev1beta1.SubnetworkKindSubnetwork),
						Metadata: &metav1.ObjectMeta{
							Annotations: &map[string]string{crnAnnotation: "subnetwork"},
							Name:        ptr.To("ref-gcp-network-from-xr-subnetwork"),
							Labels: &map[string]string{
								"crossplane.io/composite":                     "ref-gcp-network",
								"networks.gcp.platform.upbound.io/network-id": "ref-gcp-network-from-xr",
							},
						},
						Spec: &computev1beta1.SubnetworkSpec{
							ForProvider: &computev1beta1.SubnetworkSpecForProvider{
								IPCidrRange: ptr.To("172.16.0.0/16"),
								NetworkSelector: &computev1beta1.SubnetworkSpecForProviderNetworkSelector{
									MatchControllerRef: ptr.To(true),
								},
								PrivateIPGoogleAccess: ptr.To(true),
								Region:                ptr.To("us-west2"),
								SecondaryIPRange: &[]computev1beta1.SubnetworkSpecForProviderSecondaryIPRangeItem{
									{IPCidrRange: ptr.To("10.200.0.0/14"), RangeName: ptr.To("pods")},
									{IPCidrRange: ptr.To("10.204.0.0/16"), RangeName: ptr.To("services")},
								},
							},
							ManagementPolicies: &[]computev1beta1.SubnetworkSpecManagementPoliciesItem{
								computev1beta1.SubnetworkSpecManagementPoliciesItemSubnetworkSpecManagementPoliciesItem,
							},
							ProviderConfigRef: &computev1beta1.SubnetworkSpecProviderConfigRef{
								Kind: ptr.To("ProviderConfig"),
								Name: ptr.To("default"),
							},
						},
					},
				)),
				CompositionPath: ptr.To(compositionPath),
				XrPath:          ptr.To(exampleXRPath),
				XrdPath:         ptr.To(xrdPath),
				TimeoutSeconds:  ptr.To(60),
				Validate:        ptr.To(false),
			},
		},
		// Names derive from the id when no external names are given.
		compositionTest("test-network-derived-names", xr(nil),
			computeNetwork("network", ""),
			computeSubnetwork("subnetwork", ""),
		),
		// An injected external-name observes the existing GCP object instead of
		// creating a duplicate, whatever the composed resource is called.
		compositionTest("test-network-external-names",
			xr(&map[string]string{"network": "adopted-network", "subnetwork": "adopted-subnetwork"}),
			computeNetwork("network", "adopted-network"),
			computeSubnetwork("subnetwork", "adopted-subnetwork"),
		),
	}
	out, err := yaml.Marshal(map[string]any{"items": tests})
	if err != nil {
		fmt.Fprintf(os.Stderr, "encoding YAML: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(string(out))
}

// xr is the inline XR of the tests that don't use the shipped example.
func xr(externalNames *map[string]string) metav1alpha1.CompositionTestSpecXr {
	n := platformgcpv1alpha1.Network{
		APIVersion: ptr.To(platformgcpv1alpha1.NetworkAPIVersiongcpPlatformUpboundIoV1Alpha1),
		Kind:       ptr.To(platformgcpv1alpha1.NetworkKindNetwork),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To("ref-gcp-network"), Namespace: ptr.To("default")},
		Spec: &platformgcpv1alpha1.NetworkSpec{
			Parameters: &platformgcpv1alpha1.NetworkSpecParameters{
				ID:                 ptr.To("ref-gcp-network-from-xr"),
				ManagementPolicies: managementPolicies(),
				ProviderConfigName: ptr.To("default"),
				Region:             ptr.To("us-west2"),
				ExternalNames:      externalNames,
			},
		},
	}
	var out metav1alpha1.CompositionTestSpecXr
	convert(n, &out)
	return out
}

// computeNetwork expects the composed Network; externalName "" asserts none.
func computeNetwork(crn, externalName string) computev1beta1.Network {
	return computev1beta1.Network{
		APIVersion: ptr.To(computev1beta1.NetworkAPIVersioncomputeGcpMUpboundIoV1Beta1),
		Kind:       ptr.To(computev1beta1.NetworkKindNetwork),
		Metadata:   &metav1.ObjectMeta{Annotations: annotations(crn, externalName), Name: ptr.To("ref-gcp-network-from-xr")},
		Spec: &computev1beta1.NetworkSpec{
			ForProvider: &computev1beta1.NetworkSpecForProvider{},
			ManagementPolicies: &[]computev1beta1.NetworkSpecManagementPoliciesItem{
				computev1beta1.NetworkSpecManagementPoliciesItemNetworkSpecManagementPoliciesItem,
			},
		},
	}
}

func computeSubnetwork(crn, externalName string) computev1beta1.Subnetwork {
	return computev1beta1.Subnetwork{
		APIVersion: ptr.To(computev1beta1.SubnetworkAPIVersioncomputeGcpMUpboundIoV1Beta1),
		Kind:       ptr.To(computev1beta1.SubnetworkKindSubnetwork),
		Metadata:   &metav1.ObjectMeta{Annotations: annotations(crn, externalName), Name: ptr.To("ref-gcp-network-from-xr-subnetwork")},
		Spec: &computev1beta1.SubnetworkSpec{
			ForProvider: &computev1beta1.SubnetworkSpecForProvider{Region: ptr.To("us-west2")},
			ManagementPolicies: &[]computev1beta1.SubnetworkSpecManagementPoliciesItem{
				computev1beta1.SubnetworkSpecManagementPoliciesItemSubnetworkSpecManagementPoliciesItem,
			},
		},
	}
}

// managementPolicies is the XR default, ["*"].
func managementPolicies() *[]platformgcpv1alpha1.NetworkSpecParametersManagementPoliciesItem {
	return &[]platformgcpv1alpha1.NetworkSpecParametersManagementPoliciesItem{
		platformgcpv1alpha1.NetworkSpecParametersManagementPoliciesItemNetworkSpecParametersManagementPoliciesItem,
	}
}

func annotations(crn, externalName string) *map[string]string {
	a := map[string]string{crnAnnotation: crn}
	if externalName != "" {
		a[externalNameAnnotation] = externalName
	}
	return &a
}

func compositionTest(name string, xr metav1alpha1.CompositionTestSpecXr, asserts ...any) metav1alpha1.CompositionTest {
	return metav1alpha1.CompositionTest{
		APIVersion: ptr.To(metav1alpha1.CompositionTestAPIVersionmetaDevUpboundIoV1Alpha1),
		Kind:       ptr.To(metav1alpha1.CompositionTestKindCompositionTest),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(name)},
		Spec: &metav1alpha1.CompositionTestSpec{
			AssertResources: ptr.To(resourcesToItems[metav1alpha1.CompositionTestSpecAssertResourcesItem](asserts...)),
			CompositionPath: ptr.To(compositionPath),
			XrdPath:         ptr.To(xrdPath),
			Xr:              &xr,
			TimeoutSeconds:  ptr.To(60),
			Validate:        ptr.To(false),
		},
	}
}

func resourcesToItems[T any](resources ...any) []T {
	items := make([]T, 0, len(resources))
	for _, r := range resources {
		var item T
		convert(r, &item)
		items = append(items, item)
	}
	return items
}

func convert(from, to any) {
	bs, err := json.Marshal(from)
	if err == nil {
		err = json.Unmarshal(bs, to)
	}
	if err != nil {
		panic(fmt.Sprintf("converting item: %v", err))
	}
}
