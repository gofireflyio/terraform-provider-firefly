# firefly_project_membership Resource

~> **Deprecated.** Projects no longer have members: access to a project comes from Firefly roles. On a Firefly version without project members, this resource does nothing: refresh drops it from state, and creating it fails. On an older version that still has project members, destroying it removes the user from the project.

To stop managing a membership without touching Firefly, replace the resource block with a `removed` block (Terraform 1.7+), or run `terraform state rm`:

```terraform
removed {
  from = firefly_project_membership.example
  lifecycle {
    destroy = false
  }
}
```

Managed membership of a user in a Firefly project.

## Example Usage

```terraform
resource "firefly_workflows_project" "example" {
  name        = "my-project"
  description = "Example project"
}

resource "firefly_project_membership" "admin" {
  project_id = firefly_workflows_project.example.id
  user_id    = "user123"
  email      = "admin@example.com"
  role       = "admin"
}

resource "firefly_project_membership" "member" {
  project_id = firefly_workflows_project.example.id
  user_id    = "user456"
  email      = "member@example.com"
  role       = "member"
}
```

## Argument Reference

The following arguments are supported:

* `project_id` - (Required) The ID of the project. Changing this forces a new resource to be created.
* `user_id` - (Required) The ID of the user to add to the project. Changing this forces a new resource to be created.
* `email` - (Optional) The email address of the user. If not provided, will be fetched from the user information.
* `role` - (Required) The role of the user in the project (e.g., 'admin', 'member', 'viewer').

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - The unique identifier for the membership in the format `project_id:user_id`.

## Import

On an older Firefly version that still has project members, memberships can be imported using the format `project_id:user_id`. On current versions import fails, because the membership no longer exists:

```bash
terraform import firefly_project_membership.example project-123:user-456
```

## Notes

- On an older Firefly version that still has project members, deleting a membership from Terraform removes the user from the project. On current versions it does nothing.
- Changing the `project_id` or `user_id` will force the creation of a new resource.
- Role updates are handled by removing and re-adding the user with the new role.