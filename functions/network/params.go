package main

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/crossplane/function-sdk-go/errors"

	platformgcpv1alpha1 "dev.upbound.io/models/io/upbound/platform/gcp/v1alpha1"
)

// The composition resource names this function emits.
const (
	keyNetwork    = "network"
	keySubnetwork = "subnetwork"
)

// maxNameLength and validName are GCP's rules for network and subnetwork names.
// GCP rejects a bad one only at apply.
// https://cloud.google.com/compute/docs/reference/rest/v1/subnetworks/insert
const maxNameLength = 63

var validName = regexp.MustCompile(`^[a-z]([-a-z0-9]*[a-z0-9])?$`)

// parameters are the XR's spec.parameters, validated.
type parameters struct {
	id                 string
	region             string
	providerConfigName string
	managementPolicies []string
	externalNames      map[string]string
}

// subnetworkName is the subnetwork's metadata.name, which is also its GCP
// identifier unless an external name adopts an existing subnetwork.
func (p *parameters) subnetworkName() string { return p.id + "-subnetwork" }

func validName63(n string) bool {
	return utf8.RuneCountInString(n) <= maxNameLength && validName.MatchString(n)
}

func quoteAll(ss []string) string {
	q := make([]string, len(ss))
	for i, s := range ss {
		q[i] = "'" + s + "'"
	}
	return "[" + strings.Join(q, ", ") + "]"
}

func parseParameters(xr *platformgcpv1alpha1.Network) (*parameters, error) {
	var in platformgcpv1alpha1.NetworkSpecParameters
	if xr.Spec != nil && xr.Spec.Parameters != nil {
		in = *xr.Spec.Parameters
	}
	p := &parameters{externalNames: map[string]string{}}
	if in.ID != nil {
		p.id = *in.ID
	}
	if in.Region != nil {
		p.region = *in.Region
	}
	if in.ProviderConfigName != nil {
		p.providerConfigName = *in.ProviderConfigName
	}
	if in.ManagementPolicies != nil {
		for _, m := range *in.ManagementPolicies {
			p.managementPolicies = append(p.managementPolicies, string(m))
		}
	}
	if len(p.managementPolicies) == 0 {
		p.managementPolicies = []string{"*"}
	}
	if in.ExternalNames != nil {
		p.externalNames = *in.ExternalNames
	}

	// An unknown or empty key creates a duplicate instead of adopting.
	validKeys := []string{keyNetwork, keySubnetwork}
	var unknown, empty []string
	for k, v := range p.externalNames {
		if !slices.Contains(validKeys, k) {
			unknown = append(unknown, k)
		} else if v == "" {
			empty = append(empty, k)
		}
	}
	sort.Strings(unknown)
	sort.Strings(empty)
	if len(unknown) > 0 {
		return nil, errors.New(fmt.Sprintf("spec.parameters.externalNames has unknown key(s) %s; valid keys for this Network are %s", quoteAll(unknown), quoteAll(validKeys)))
	}
	if len(empty) > 0 {
		return nil, errors.New(fmt.Sprintf("spec.parameters.externalNames has an empty value for key(s) %s; an empty external-name adopts nothing and drops back to the generated resource name, so omit the key instead", quoteAll(empty)))
	}

	// The network's GCP name is the id unless an external name replaces it.
	networkName := p.id
	if n, ok := p.externalNames[keyNetwork]; ok {
		networkName = n
	}
	if !validName63(networkName) {
		return nil, errors.New(fmt.Sprintf("spec.parameters.id yields network name '%s', which is not a valid compute network name; a name is at most 63 characters, lowercase letters, numbers and hyphens, starts with a letter and ends with a letter or number, so adjust spec.parameters.id", networkName))
	}

	// A derived name only reaches GCP when the resource is not adopted by an
	// external name; otherwise it is just a Kubernetes object name.
	if _, adopted := p.externalNames[keySubnetwork]; !adopted && !validName63(p.subnetworkName()) {
		return nil, errors.New(fmt.Sprintf("spec.parameters.id yields derived name(s) %s, which are not valid subnetwork names; the subnetwork is named '{id}-subnetwork' and a name is at most 63 characters, lowercase letters, numbers and hyphens, starting with a letter and ending with a letter or number, so keep spec.parameters.id at 52 characters or fewer", quoteAll([]string{p.subnetworkName()})))
	}
	return p, nil
}
