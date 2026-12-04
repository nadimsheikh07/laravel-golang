package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"

	"app/models"
	"app/tests"
)

func TestRolesAPIProvidesCRUD(t *testing.T) {
	client := tests.New(t)
	loginDemoAdmin(t, client)

	client.GetJSON("/api/admin/roles").AssertOK()

	role := client.PostJSON("/api/admin/roles", map[string]string{"name": "Editor"}).
		AssertCreated().JSON[models.Role]()
	if role.ID == 0 || role.Name != "Editor" {
		t.Fatalf("created role = %#v, want a persisted Editor role", role)
	}

	client.GetJSON("/api/admin/roles").AssertOK().AssertJSONFragment(map[string]any{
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

	client.PostJSON("/api/admin/roles", map[string]string{"name": "Viewer"}).AssertCreated()
	client.PutJSON(rolePath(role.ID), map[string]string{"name": "Viewer"}).AssertConflict()

	client.Delete(rolePath(role.ID)).AssertNoContent()
	client.GetJSON(rolePath(role.ID)).AssertNotFound()
}

func TestRolesAPIRequiresAName(t *testing.T) {
	client := tests.New(t)
	loginDemoAdmin(t, client)

	client.PostJSON("/api/admin/roles", map[string]string{}).AssertUnprocessable()
}

func TestRolesAPIListsSeededRolesWithNullableTimestamps(t *testing.T) {
	client := tests.New(t)
	loginDemoAdmin(t, client)

	client.GetJSON("/api/admin/roles").AssertOK().AssertJSONFragment(map[string]any{"name": "admin"})
}

func TestAdminAPIRequiresLogin(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/admin/roles").AssertUnauthorized()
}

func loginDemoAdmin(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	client.Seed("roles")
	client.Seed("permissions")
	client.Seed("admin")
	client.PostJSON("/api/auth/login", map[string]string{
		"email":    "admin@example.test",
		"password": "ChangeMe123!",
	}).AssertOK()
}

func rolePath(roleID int64) string {
	return "/api/admin/roles/" + strconv.FormatInt(roleID, 10)
}
