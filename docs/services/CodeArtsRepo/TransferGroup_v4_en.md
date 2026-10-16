# TransferGroup

This API is used to transfer a repository group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/groups/{{group_id}}/transfer`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
