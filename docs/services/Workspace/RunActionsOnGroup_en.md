# RunActionsOnGroup

Perform operations on user groups, such as adding and deleting users.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/groups/{{group_id}}/actions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    Desktop user group ID.
  --op_type
    required    string    body    Operation type.
    * ADD: adding
    * DELETE: deleting
  --user_ids.[N]
    required    array<string>    body    IDs of users to be added or removed.
```

## Examples

1. Run `hcloud Workspace RunActionsOnGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace RunActionsOnGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "op_type": "value",
    "user_ids": [
      {}
    ]
  },
  "path": {
    "group_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace RunActionsOnGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
