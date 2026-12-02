package main

import (
	"k8s.io/utils/ptr"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	computev1beta1 "dev.upbound.io/models/io/upbound/m/gcp/compute/v1beta1"
)

const (
	networkIDLabel     = "networks.gcp.platform.upbound.io/network-id"
	externalNameAnnKey = "crossplane.io/external-name"
)

// metadata is the metadata of every composed resource, so the external-name
// injection covers all of them at one point. Crossplane adds the
// composition-resource-name annotation from the desired resources' keys.
func (p *parameters) metadata(key, name string) *metav1.ObjectMeta {
	m := &metav1.ObjectMeta{
		Name:   ptr.To(name),
		Labels: &map[string]string{networkIDLabel: p.id},
	}
	if ext, ok := p.externalNames[key]; ok {
		m.Annotations = &map[string]string{externalNameAnnKey: ext}
	}
	return m
}

func network(p *parameters) *computev1beta1.Network {
	policies := make([]computev1beta1.NetworkSpecManagementPoliciesItem, len(p.managementPolicies))
	for i, m := range p.managementPolicies {
		policies[i] = computev1beta1.NetworkSpecManagementPoliciesItem(m)
	}
	n := &computev1beta1.Network{
		APIVersion: ptr.To(computev1beta1.NetworkAPIVersioncomputeGcpMUpboundIoV1Beta1),
		Kind:       ptr.To(computev1beta1.NetworkKindNetwork),
		Metadata:   p.metadata(keyNetwork, p.id),
		Spec: &computev1beta1.NetworkSpec{
			ForProvider: &computev1beta1.NetworkSpecForProvider{
				AutoCreateSubnetworks: ptr.To(false),
				RoutingMode:           ptr.To("REGIONAL"),
			},
			ManagementPolicies: &policies,
		},
	}
	if p.providerConfigName != "" {
		n.Spec.ProviderConfigRef = &computev1beta1.NetworkSpecProviderConfigRef{
			Kind: ptr.To("ProviderConfig"),
			Name: ptr.To(p.providerConfigName),
		}
	}
	return n
}

func subnetwork(p *parameters) *computev1beta1.Subnetwork {
	policies := make([]computev1beta1.SubnetworkSpecManagementPoliciesItem, len(p.managementPolicies))
	for i, m := range p.managementPolicies {
		policies[i] = computev1beta1.SubnetworkSpecManagementPoliciesItem(m)
	}
	s := &computev1beta1.Subnetwork{
		APIVersion: ptr.To(computev1beta1.SubnetworkAPIVersioncomputeGcpMUpboundIoV1Beta1),
		Kind:       ptr.To(computev1beta1.SubnetworkKindSubnetwork),
		Metadata:   p.metadata(keySubnetwork, p.subnetworkName()),
		Spec: &computev1beta1.SubnetworkSpec{
			ForProvider: &computev1beta1.SubnetworkSpecForProvider{
				IPCidrRange:           ptr.To("172.16.0.0/16"),
				Region:                ptr.To(p.region),
				NetworkSelector:       &computev1beta1.SubnetworkSpecForProviderNetworkSelector{MatchControllerRef: ptr.To(true)},
				PrivateIPGoogleAccess: ptr.To(true),
				SecondaryIPRange: &[]computev1beta1.SubnetworkSpecForProviderSecondaryIPRangeItem{
					{IPCidrRange: ptr.To("10.200.0.0/14"), RangeName: ptr.To("pods")},
					{IPCidrRange: ptr.To("10.204.0.0/16"), RangeName: ptr.To("services")},
				},
			},
			ManagementPolicies: &policies,
		},
	}
	if p.providerConfigName != "" {
		s.Spec.ProviderConfigRef = &computev1beta1.SubnetworkSpecProviderConfigRef{
			Kind: ptr.To("ProviderConfig"),
			Name: ptr.To(p.providerConfigName),
		}
	}
	return s
}
