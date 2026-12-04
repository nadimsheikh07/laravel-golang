package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestAdminCanManagePermissionsRolesAndUsers(t *testing.T) {
	client := tests.New(t)
	loginDemoAdmin(t, client)

	permission := client.PostJSON("/api/admin/permissions", map[string]string{
		"name": "Inspect reports",
		"slug": "reports.inspect",
	}).AssertCreated().JSON[models.Permission]()
	client.GetJSON("/api/admin/permissions/" + idPath(permission.ID)).AssertOK().AssertJSONFragment(map[string]any{
		"slug": "reports.inspect",
	})
	client.PutJSON("/api/admin/permissions/"+idPath(permission.ID), map[string]string{
		"name": "Read reports",
		"slug": "reports.read",
	}).AssertOK()

	role := client.PostJSON("/api/admin/roles", map[string]any{
		"name":           "Report reader",
		"permission_ids": []int64{permission.ID},
	}).AssertCreated().JSON[models.Role]()
	if len(role.Permissions) != 1 || role.Permissions[0].ID != permission.ID {
		t.Fatalf("created role permissions = %#v, want permission %d", role.Permissions, permission.ID)
	}
	client.PutJSON("/api/admin/roles/"+idPath(role.ID), map[string]any{
		"name":           "Report editor",
		"permission_ids": []int64{permission.ID},
	}).AssertOK()

	user := client.PostJSON("/api/admin/users", map[string]any{
		"name":     "Report user",
		"email":    "report-user@example.test",
		"password": "ReportPassword123!",
		"role_ids": []int64{role.ID},
	}).AssertCreated().JSON[models.User]()
	if len(user.Roles) != 1 || user.Roles[0].ID != role.ID {
		t.Fatalf("created user roles = %#v, want role %d", user.Roles, role.ID)
	}
	client.GetJSON("/api/admin/users/" + idPath(user.ID)).AssertOK().AssertJSONMissingPath("password")
	client.PutJSON("/api/admin/users/"+idPath(user.ID), map[string]any{
		"name":     "Updated report user",
		"email":    "report-user@example.test",
		"role_ids": []int64{role.ID},
	}).AssertOK().AssertJSONFragment(map[string]any{"name": "Updated report user"})

	client.Delete("/api/admin/users/" + idPath(user.ID)).AssertNoContent()
	client.Delete("/api/admin/roles/" + idPath(role.ID)).AssertNoContent()
	client.Delete("/api/admin/permissions/" + idPath(permission.ID)).AssertNoContent()
}

func TestRolePermissionsRestrictAdminAPI(t *testing.T) {
	client := tests.New(t)
	loginDemoAdmin(t, client)

	permission, err := model.Query[models.Permission]().WhereEq("slug", "categories.view").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	role := client.PostJSON("/api/admin/roles", map[string]any{
		"name":           "Category reader",
		"permission_ids": []int64{permission.ID},
	}).AssertCreated().JSON[models.Role]()
	user := client.PostJSON("/api/admin/users", map[string]any{
		"name":     "Category reader",
		"email":    "category-reader@example.test",
		"password": "ReaderPassword123!",
		"role_ids": []int64{role.ID},
	}).AssertCreated().JSON[models.User]()

	reader := client.NewBrowser()
	reader.PostJSON("/api/auth/login", map[string]string{
		"email":    user.Email,
		"password": "ReaderPassword123!",
	}).AssertOK()
	reader.GetJSON("/api/admin/categories").AssertOK()
	reader.PostJSON("/api/admin/categories", map[string]string{
		"name": "Restricted category",
		"slug": "restricted-category",
	}).AssertForbidden()
}

func TestCrudGrantsCannotAssignRolesOrPermissions(t *testing.T) {
	client := tests.New(t)
	loginDemoAdmin(t, client)

	userCreate, err := model.Query[models.Permission]().WhereEq("slug", "users.create").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	roleUpdate, err := model.Query[models.Permission]().WhereEq("slug", "roles.update").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	adminRole, err := model.Query[models.Role]().WhereEq("name", "admin").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	limitedRole := client.PostJSON("/api/admin/roles", map[string]any{
		"name":           "Limited manager",
		"permission_ids": []int64{userCreate.ID, roleUpdate.ID},
	}).AssertCreated().JSON[models.Role]()
	client.PostJSON("/api/admin/users", map[string]any{
		"name":     "Limited manager",
		"email":    "limited-manager@example.test",
		"password": "LimitedPassword123!",
		"role_ids": []int64{limitedRole.ID},
	}).AssertCreated()
	targetRole := client.PostJSON("/api/admin/roles", map[string]string{
		"name": "Escalation target",
	}).AssertCreated().JSON[models.Role]()

	limited := client.NewBrowser()
	limited.PostJSON("/api/auth/login", map[string]string{
		"email":    "limited-manager@example.test",
		"password": "LimitedPassword123!",
	}).AssertOK()
	limited.PostJSON("/api/admin/users", map[string]any{
		"name":     "Escalated user",
		"email":    "escalated@example.test",
		"password": "EscalatedPassword123!",
		"role_ids": []int64{adminRole.ID},
	}).AssertForbidden()
	limited.PutJSON("/api/admin/roles/"+idPath(targetRole.ID), map[string]any{
		"name":           "Escalation target",
		"permission_ids": []int64{userCreate.ID},
	}).AssertForbidden()
}

func idPath(id int64) string {
	return strconv.FormatInt(id, 10)
}
