# TransferGroup

This API is used to transfer a repository group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/groups/{{group_id}}/transfer`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    integer    path    **Definition**
    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
    **Default Value**
    N/A
  --owner_id
    required    integer    body    ID of the target transfer user
```

## Examples

```bash
hcloud CodeArtsRepo TransferGroup/v4 --cli-profile=profileName --group_id=1 --owner_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    Repository group ID
  full_name
    string    Full name of the repository group
  full_path
    string    Full path of the repository group
  my_role.id
    integer    Member ID
  my_role.access_level
    integer    Member role value
  my_role.role_namecn
    string    Role name (CN)
  my_role.role_namen
    string    Role name
  my_role.source_id
    integer    Source repository group ID
  my_role.source_type
    string    Source type
  my_role.user_id
    integer    User ID
  my_role.notification_level
    integer    Suggestion level
  my_role.created_at
    string    Creation time
  my_role.updated_at
    string    Update time.
  my_role.created_by_id
    integer    Creator ID
  my_role.invite_email
    string    Invitation email
  my_role.invite_token
    string    Invitation token
  my_role.invite_accepted_at
    string    Invitation acceptance time
  my_role.requested_at
    string    Request time
  my_role.expires_at
    string    Expiration time
  my_role.limited
    boolean    Limit
  my_role.isProjectAdmin
    integer    Project administrator or not
  my_role.isGroupCreator
    integer    Organization creator or not
  my_role.isRepoCreator
    integer    Repository creator or not
  my_role.roleShowFlag
    integer    Display flag
  name
    string    Repository group name
  parent_id
    integer    Parent ID of the repository group
  creator_id
    integer    Repository group owner ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "creator_id": 9124,
  "full_name": "2b4a0a1743fe45d4869aff725b8c8293 / group2 / group2.1",
  "full_path": "2b4a0a1743fe45d4869aff725b8c8293/group2/group2.1",
  "id": 2111892588,
  "my_role": {
    "access_level": "50",
    "created_at": "2025-02-19T00:32:17+08:00",
    "created_by_id": null,
    "expires_at": null,
    "id": 714996,
    "invite_accepted_at": null,
    "invite_email": null,
    "invite_token": null,
    "isGroupCreator": null,
    "isProjectAdmin": null,
    "isRepoCreator": null,
    "limited": false,
    "notification_level": 3,
    "requested_at": null,
    "roleShowFlag": null,
    "role_namecn": null,
    "role_namen": null,
    "source_id": 2111890734,
    "source_type": "Namespace",
    "updated_at": "2025-02-18T16:32:56+08:00",
    "user_id": 7574
  },
  "name": "group2.1",
  "parent_id": 2111892586
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
