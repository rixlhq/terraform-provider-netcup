package main

import (
	"fmt"
	"sort"
	"strings"
)

// apiProfile holds the per-API defaults selected with --api.
type apiProfile struct {
	specURL      string
	baselinePath string
	// displayName is used in the report heading.
	displayName string
	// marker identifies the drift issue belonging to this API.
	marker string
}

const (
	apiSCP      = "scp"
	apiCloudDNS = "clouddns"
)

func apiProfiles() map[string]apiProfile {
	return map[string]apiProfile{
		apiSCP: {
			specURL:      "https://www.servercontrolpanel.de/scp-core/api/v1/openapi",
			baselinePath: "tools/openapidrift/baseline/scp.json",
			displayName:  "SCP",
			marker:       "<!-- openapi-drift-report -->",
		},
		apiCloudDNS: {
			specURL:      "https://api.netcup.com/v1/openapi.json",
			baselinePath: "tools/openapidrift/baseline/clouddns.json",
			displayName:  "CloudDNS",
			marker:       "<!-- openapi-drift-report:clouddns -->",
		},
	}
}

// lookupProfile returns the profile for api, treating an empty name as SCP.
func lookupProfile(api string) (apiProfile, error) {
	if api == "" {
		api = apiSCP
	}
	profiles := apiProfiles()
	profile, ok := profiles[api]
	if !ok {
		names := make([]string, 0, len(profiles))
		for name := range profiles {
			names = append(names, name)
		}
		sort.Strings(names)
		return apiProfile{}, fmt.Errorf("unknown --api %q (want one of %s)", api, strings.Join(names, ", "))
	}
	return profile, nil
}

// withDefaults fills the spec URL and baseline path that were not set explicitly.
func (cfg config) withDefaults() (config, error) {
	profile, err := lookupProfile(cfg.api)
	if err != nil {
		return config{}, err
	}
	if cfg.specURL == "" {
		cfg.specURL = profile.specURL
	}
	if cfg.baselinePath == "" {
		cfg.baselinePath = profile.baselinePath
	}
	return cfg, nil
}
