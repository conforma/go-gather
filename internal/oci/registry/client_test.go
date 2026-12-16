// Copyright The Enterprise Contract Contributors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: Apache-2.0

package registry

import (
	"net/http"
	"slices"
	"strconv"
	"testing"

	"github.com/spf13/viper"
	"oras.land/oras-go/v2/registry"
	"oras.land/oras-go/v2/registry/remote"
	"oras.land/oras-go/v2/registry/remote/auth"
)

func TestRepositoryPlainHTTP(t *testing.T) {
	no := false
	yes := true
	cases := []struct {
		name      string
		flag      *bool
		registry  string
		plainHTTP bool
	}{
		{
			name:      "tls=false",
			flag:      &no,
			plainHTTP: true,
		},
		{
			name:      "tls=true",
			flag:      &yes,
			plainHTTP: false,
		},
		{
			name:      "hostname=localhost:5000",
			registry:  "localhost:5000",
			plainHTTP: true,
		},
		{
			name:      "hostname=[::1]:5000",
			registry:  "[::1]:5000",
			plainHTTP: true,
		},
		{
			name:      "hostname=localhost:5000,tls=true",
			flag:      &yes,
			registry:  "localhost:5000",
			plainHTTP: false,
		},
		{
			name:      "hostname=[::1]:5000,tls=true",
			flag:      &yes,
			registry:  "[::1]:5000",
			plainHTTP: false,
		},
		{
			name:      "hostname=quay.io",
			registry:  "quay.io",
			plainHTTP: false,
		},
		{
			name:      "hostname=quay.io,tls=false",
			flag:      &no,
			registry:  "quay.io",
			plainHTTP: true,
		},
		{
			name:      "hostname=quay.io,tls=false",
			flag:      &yes,
			registry:  "quay.io",
			plainHTTP: false,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := remote.Repository{}

			if c.registry != "" {
				r.Reference = registry.Reference{Registry: c.registry}
			}

			viper.AutomaticEnv()
			viper.SetEnvPrefix("TEST")
			if c.flag != nil {
				t.Setenv("TEST_TLS", strconv.FormatBool(*c.flag))
			}

			err := SetupClient(&r, nil)
			if err != nil {
				t.Fatal(err)
			}

			if expected, got := c.plainHTTP, r.PlainHTTP; expected != got {
				t.Errorf("PlainHTTP = %v, expected %v", got, expected)
			}
		})
	}
}

func TestSetupClientTransportPassthrough(t *testing.T) {
	customTransport := &http.Transport{
		DisableKeepAlives: true,
	}

	r := remote.Repository{}
	r.Reference = registry.Reference{Registry: "quay.io"}

	err := SetupClient(&r, customTransport)
	if err != nil {
		t.Fatal(err)
	}

	// The repository's Client is an *auth.Client wrapping an *http.Client.
	// Verify the http.Client's transport is our custom one, not wrapped in retry.
	authClient, ok := r.Client.(*auth.Client)
	if !ok {
		t.Fatalf("expected *auth.Client, got %T", r.Client)
	}
	httpClient := authClient.Client
	if httpClient.Transport != customTransport {
		t.Errorf("expected custom transport passed through, got %T", httpClient.Transport)
	}
}

func TestSetupClientBlocksPrivateBearerRealmPrefixes(t *testing.T) {
	r := remote.Repository{}
	r.Reference = registry.Reference{Registry: "quay.io"}

	if err := SetupClient(&r, nil); err != nil {
		t.Fatal(err)
	}

	authClient, ok := r.Client.(*auth.Client)
	if !ok {
		t.Fatalf("expected *auth.Client, got %T", r.Client)
	}

	want := append(auth.DefaultBlockedRealmPrefixes(), auth.PrivateRealmPrefixes()...)
	if !slices.Equal(authClient.BlockedRealmPrefixes, want) {
		t.Errorf("BlockedRealmPrefixes = %v, want %v", authClient.BlockedRealmPrefixes, want)
	}
}
