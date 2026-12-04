package feature_test

import (
	"strconv"
	"testing"

	"app/models"
	"app/tests"
)

func TestRolesAPIProvidesCRUD(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/roles").AssertOK().AssertJSON([]models.Role{})

	role := client.PostJSON("/api/roles", map[string]string{"name": "Editor"}).
		AssertCreated().JSON[models.Role]()
	if role.ID == 0 || role.Name != "Editor" {
		t.Fatalf("created role = %#v, want a persisted Editor role", role)
	}

	client.GetJSON("/api/roles").AssertOK().AssertJSONFragment(map[string]any{
		"id":   role.ID,
		"name": "Editor",
	})
	client.GetJSON(rolePath(role.ID)).AssertOK().AssertJSONFragment(map[string]any{
		"id":   role.ID,
		"name": "Editor",
	})

	client.PutJSON(rolePath(role.ID), map[string]string{"name": "Administrator"}).
		AssertOK().AssertJSONFragment(map[string]any{
		"id":   role.ID,
		"name": "Administrator",
	})

	client.PostJSON("/api/roles", map[string]string{"name": "Viewer"}).AssertCreated()
	client.PutJSON(rolePath(role.ID), map[string]string{"name": "Viewer"}).AssertConflict()

	client.Delete(rolePath(role.ID)).AssertNoContent()
	client.GetJSON(rolePath(role.ID)).AssertNotFound()
}

func TestRolesAPIRequiresAName(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/roles", map[string]string{}).AssertUnprocessable()
}

func TestRolesAPIListsSeededRolesWithNullableTimestamps(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	roles := client.GetJSON("/api/roles").AssertOK().JSON[[]models.Role]()
	if len(roles) != 3 {
		t.Fatalf("got %d seeded roles, want 3", len(roles))
	}
}

func rolePath(roleID int64) string {
	return "/api/roles/" + strconv.FormatInt(roleID, 10)
}
