# RestartGaussMySqlNode

This API is used to reboot a node.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/restart`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --node_id
    required    string    path    Node ID.
  --delay
    optional    boolean    body    Whether the instance node will be rebooted with a delay. 
    
    - **true**: The node will be rebooted during the specified maintenance window.
    - **false** (default value): The node will be rebooted immediately.
```

## Examples

1. Run `hcloud GaussDB RestartGaussMySqlNode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB RestartGaussMySqlNode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "delay": true
  },
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB RestartGaussMySqlNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "d5169969-e391-482a-9755-042b2d83ed17"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
