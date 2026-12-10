package cmd

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"code.cloudfoundry.org/uaa-cli/cli"
	uaa "github.com/cloudfoundry-community/go-uaa"
	"golang.org/x/oauth2"
)

type commandResponseTransport struct {
	request *http.Request
	body    string
}

func (transport *commandResponseTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	transport.request = request
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(strings.NewReader(transport.body)),
		Request:    request,
	}, nil
}

func TestCommandResponseCompatibility(t *testing.T) {
	const ecX = "gI0GAILBdu7T53akrFmMyGcsF3n5dO7MmwNBHKW5SV0"
	const ecY = "SLW_xSffzlPWrHEVI30DHM_4egVwt3NQqeUD7nMFpps"
	const ecKey = `{"kty":"EC","kid":"test","alg":"ES256","use":"sig","crv":"P-256","x":"` + ecX + `","y":"` + ecY + `"}`
	ecFields := map[string]string{"crv": `"P-256"`, "x": `"` + ecX + `"`, "y": `"` + ecY + `"`}
	for _, tc := range []struct {
		name       string
		path       string
		attributes string
		response   string
		run        func(*uaa.API) error
		array      bool
		want       map[string]string
	}{
		{
			name: "list-users", path: "/Users", attributes: "id,emails.value",
			response: `{"startIndex":1,"itemsPerPage":1,"totalResults":1,"resources":[{"id":"u","emails.value":["u@example.com"]}]}`,
			run: func(api *uaa.API) error {
				return ListUsersCmd(api, cli.NewJsonPrinter(log), "", "", "", "id,emails.value")
			},
			array: true, want: map[string]string{"id": `"u"`, "emails.value": `["u@example.com"]`},
		},
		{
			name: "list-groups", path: "/Groups", attributes: "id,meta.created",
			response: `{"startIndex":1,"itemsPerPage":1,"totalResults":1,"resources":[{"id":"g","meta.created":"2026-01-01T00:00:00Z"}]}`,
			run: func(api *uaa.API) error {
				return ListGroupsCmd(api, cli.NewJsonPrinter(log), "", "", "", "id,meta.created")
			},
			array: true, want: map[string]string{"id": `"g"`, "meta.created": `"2026-01-01T00:00:00Z"`},
		},
		{name: "get-token-key", path: "/token_key", response: ecKey, run: GetTokenKeyCmd, want: ecFields},
		{name: "get-token-keys", path: "/token_keys", response: `{"keys":[` + ecKey + `]}`, run: GetTokenKeysCmd, array: true, want: ecFields},
		{
			name: "userinfo", path: "/userinfo", run: UserinfoCmd,
			response: `{"user_id":"u","email_verified":true,"roles":["developer"],"user_attributes":{"team":["identity"]},"previous_logon_time":null}`,
			want:     map[string]string{"email_verified": "true", "roles": `["developer"]`, "user_attributes": `{"team":["identity"]}`, "previous_logon_time": "null"},
		},
		{
			name: "userinfo preserves false and empty claims", path: "/userinfo", run: UserinfoCmd,
			response: `{"user_id":"u","email_verified":false,"roles":[],"user_attributes":{},"previous_logon_time":0}`,
			want:     map[string]string{"email_verified": "false", "roles": "[]", "user_attributes": "{}", "previous_logon_time": "0"},
		},
		{
			name: "info", path: "/info", run: InfoCmd,
			response: `{"app":{"version":"79"},"showLoginLinks":true,"idpDefinitions":{"saml-example":"https://uaa.example.test/saml2/authenticate/saml-example"}}`,
			want:     map[string]string{"showLoginLinks": "true"},
		},
		{
			name: "info preserves false login links", path: "/info", run: InfoCmd,
			response: `{"app":{"version":"79"},"showLoginLinks":false}`,
			want:     map[string]string{"showLoginLinks": "false"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			originalLog := log
			t.Cleanup(func() { log = originalLog })
			log = cli.NewLogger(io.Discard, &output, io.Discard, io.Discard)

			transport := &commandResponseTransport{body: tc.response}
			api, err := uaa.New("https://uaa.example.test", uaa.WithToken(&oauth2.Token{AccessToken: "test"}), uaa.WithClient(&http.Client{Transport: transport}))
			if err != nil {
				t.Fatal(err)
			}
			if err := tc.run(api); err != nil {
				t.Fatal(err)
			}
			if transport.request == nil || transport.request.Method != http.MethodGet || transport.request.URL.Path != tc.path || transport.request.URL.Query().Get("attributes") != tc.attributes {
				t.Fatalf("expected GET %s with attributes %q, got %v", tc.path, tc.attributes, transport.request)
			}
			var fields map[string]any
			if tc.array {
				var items []map[string]any
				if err := json.Unmarshal(output.Bytes(), &items); err != nil {
					t.Fatal(err)
				}
				if len(items) != 1 {
					t.Fatalf("got %d items, want 1", len(items))
				}
				fields = items[0]
			} else if err := json.Unmarshal(output.Bytes(), &fields); err != nil {
				t.Fatal(err)
			}
			for key, wantJSON := range tc.want {
				got, ok := fields[key]
				if !ok {
					t.Errorf("output missing %q", key)
					continue
				}
				var want any
				if err := json.Unmarshal([]byte(wantJSON), &want); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("%s = %#v, want %#v", key, got, want)
				}
			}
		})
	}
}
