# RemoveAgentPath

This API is used to remove the file paths added for backup.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/agents/{{agent_id}}/remove-path`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agent_id
    required    string    path    Client ID
  --remove_path.[N]
    required    array<string>    body    Details of the paths to be removed
```

## Examples

1. Run `hcloud CBR RemoveAgentPath --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR RemoveAgentPath --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "remove_path": [
      {}
    ]
  },
  "path": {
    "agent_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CBR RemoveAgentPath --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  removed.[N]
    array<string>    List of the removed paths
  not_existed.[N]
    array<string>    List of the paths that are not existed
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "not_existed": [
    "/home"
  ],
  "removed": [
    "/tmp"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
