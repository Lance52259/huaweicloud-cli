# ListAppGroups

This API is used to query a group list.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v1/projects/{{project_id}}/applications/groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CodeArtsDeploy ListAppGroups --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].id
    string    Group ID
  result.[N].name
    string    Group name
  result.[N].project_id
    string    Project ID
  result.[N].path
    string    Group path
  result.[N].parent_id
    string    Parent group ID. The ID of the first level is null.
  result.[N].ordinal
    integer    Group sorting field
  result.[N].create_user_id
    string    ID of the group creator
  result.[N].last_update_user_id
    string    ID of the user who last updates the group
  result.[N].count
    integer    Total number of applications in the group
  status
    string    Request success or failure status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "children": [],
      "count": 0,
      "create_user_id": "057842a25b000f6b1fcbc014a9cccccc",
      "id": "55ad749142fc405398aad372a1f9eff1",
      "last_update_user_id": "057842a25b000f6b1fcbc014a9cccccc",
      "name": "group_1",
      "ordinal": 1,
      "parent_id": null,
      "path": "55ad749142fc405398aad372a1f9eff1",
      "project_id": "0a38ce9ba3c740c199a0f872b6163661"
    }
  ],
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
