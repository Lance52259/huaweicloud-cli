# CancelConnectionProcess

Kill process

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/instance/kill-process`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --process_ids.[N]
    required    array<string>    body    The list of ids for scanning and killing sessions
  --kill_all
    optional    boolean    body    Whether to scan and kill all sessions
  --node_id
    optional    string    body    Instance Node ID, unique identifier of the instance node
  --node_role
    optional    string    body    node role
```

## Examples

1. Run `hcloud DAS CancelConnectionProcess --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CancelConnectionProcess --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "kill_all": true,
    "node_id": "value",
    "node_role": "value",
    "process_ids": [
      {}
    ]
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CancelConnectionProcess --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Kill process count
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
