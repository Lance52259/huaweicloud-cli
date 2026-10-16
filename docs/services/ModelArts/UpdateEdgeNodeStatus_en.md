# UpdateEdgeNodeStatus

Start or stop a service instance on an edge node.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/services/{{service_id}}/nodes/{{node_id}}/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --node_id
    required    string    path    Edge node ID You can obtain the value after creating an edge node on IEF.
  --service_id
    required    string    path    Service ID
  --status
    required    string    body    Service status. Options: 
    - **running**: A node instance running. Only a stopped node instance can be started. 
    - **stopped**: A node instance is stopped: Only a running node instance can be stopped.
```

## Examples

```bash
hcloud ModelArts UpdateEdgeNodeStatus --cli-profile=profileName --project_id=value --node_id=value --service_id=value --status=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
