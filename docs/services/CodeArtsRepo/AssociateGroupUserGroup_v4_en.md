# AssociateGroupUserGroup

This API is used to associate a repository group with a member group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/{{project_id}}/groups/{{group_id}}/user-group/{{user_group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    integer    path    **Definition**
    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
    **Default Value**
    N/A
  --user_group_id
    required    string    path    **Definition**
    Member group ID.
    **Range**
    String length: 32 characters.
```

## Examples

```bash
hcloud CodeArtsRepo AssociateGroupUserGroup/v4 --cli-profile=profileName --project_id=value --group_id=1 --user_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "failure": [],
  "success": [
    {
      "iam_id": "4a7049ad346d43419328a37b93b38ad4",
      "id": 10091,
      "name": "paas_codeartsrepo_f30041672_01"
    },
    {
      "iam_id": "4a7049ad346d43419328a37b93b38ad4",
      "id": 9443,
      "name": "example_name"
    },
    {
      "iam_id": "4a7049ad346d43419328a37b93b38ad4",
      "id": 9405,
      "name": "example_name"
    }
  ]
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
