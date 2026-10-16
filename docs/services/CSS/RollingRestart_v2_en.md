# RollingRestart

This API is used to restart nodes one by one, which requires a long time when the nodes have a large number of indexes.

- Service: CSS (CSS)
- API Version: v2
- Request: `POST /v2.0/{{project_id}}/clusters/{{cluster_id}}/rolling-restart`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster you want to restart.
  --type
    required    string    body    Operation role. Its type can only be **role**.
  --value
    required    string    body    Instance type. (At least one data node is required when you configure instance types.) Use commas (,) to separate multiple types. For example:
    
    - **ess-master** indicates a master node.
    - **ess-client** indicates a client node.
    - **ess-cold** indicates a cold data node.
    - **ess** indicates a data node.
    - **all** indicates all nodes.
```

## Examples

```bash
hcloud CSS RollingRestart/v2 --cli-profile=profileName --project_id=value --cluster_id=value --type=value --value=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
