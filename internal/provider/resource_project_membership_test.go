package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The members API is gone: creating a membership against a real Firefly API must fail clearly.
func TestAccProjectMembershipResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccProjectMembershipResourceConfig("test-user@example.com", "user123", "member"),
				ExpectError: regexp.MustCompile("Project membership is no longer supported"),
			},
		},
	})
}

func testAccProjectMembershipResourceConfig(email, userID, role string) string {
	return fmt.Sprintf(`
resource "firefly_workflows_project" "test" {
  name        = "test-project-membership"
  description = "Test project for membership testing"
}

resource "firefly_project_membership" "test" {
  project_id = firefly_workflows_project.test.id
  user_id    = "%s"
  email      = "%s"
  role       = "%s"
}
`, userID, email, role)
}

// Upgrading with a membership still in state: once the API answers 404, refresh drops it,
// removing it from config applies cleanly, and keeping it in config fails with a clear error.
func TestProjectMembershipResource_MembersAPIGone(t *testing.T) {
	var gone atomic.Bool
	server := membersServer(func(*http.Request) bool { return gone.Load() })
	defer server.Close()

	providerConfig, withMembership := membershipConfigs(server.URL)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: withMembership,
				Check:  resource.TestCheckResourceAttr("firefly_project_membership.test", "id", "test-project:user1"),
			},
			{
				PreConfig:          func() { gone.Store(true) },
				Config:             withMembership,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: providerConfig,
				Check:  membershipNotInState,
			},
			{
				Config:      withMembership,
				ExpectError: regexp.MustCompile("Project membership is no longer supported"),
			},
		},
	})
}

// A membership removed in Firefly between refresh and delete: the 404 on delete is not an error.
func TestProjectMembershipResource_DeleteNotFound(t *testing.T) {
	server := membersServer(func(r *http.Request) bool { return r.Method == http.MethodDelete })
	defer server.Close()

	providerConfig, withMembership := membershipConfigs(server.URL)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: withMembership},
			{Config: providerConfig, Check: membershipNotInState},
		},
	})
}

func membershipNotInState(s *terraform.State) error {
	if _, ok := s.RootModule().Resources["firefly_project_membership.test"]; ok {
		return fmt.Errorf("membership still in state")
	}
	return nil
}

// membersServer serves the members routes for user1 until gone reports true for a request, then answers 404.
func membersServer(gone func(*http.Request) bool) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/v2/login":
			json.NewEncoder(w).Encode(map[string]any{"accessToken": "t", "expiresAt": time.Now().Add(time.Hour).Unix()})
		case strings.HasSuffix(r.URL.Path, "/members") && !gone(r):
			switch r.Method {
			case http.MethodGet:
				w.Write([]byte(`[{"userId":"user1","role":"admin"}]`))
			case http.MethodPost:
				w.WriteHeader(http.StatusCreated)
				w.Write([]byte(`[{"userId":"user1","role":"admin"}]`))
			case http.MethodDelete:
				w.WriteHeader(http.StatusNoContent)
			}
		default:
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"status":404,"error":"Not Found"}`))
		}
	}))
}

func membershipConfigs(apiURL string) (providerConfig, withMembership string) {
	providerConfig = fmt.Sprintf(`
provider "firefly" {
  access_key = "test-access"
  secret_key = "test-secret"
  api_url    = %q
}
`, apiURL)
	withMembership = providerConfig + `
resource "firefly_project_membership" "test" {
  project_id = "test-project"
  user_id    = "user1"
  role       = "admin"
}
`

	return providerConfig, withMembership
}
