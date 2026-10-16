# UpdateInstance

This API is used to replace a failed node.

- Service: CSS (CSS)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/clusters/{{cluster_id}}/instance/{{instance_id}}/replace`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster where nodes are to be replaced
  --instance_id
    required    string    path    ID of the node to be replaced
  --agency
    optional    string    query    Delegate Name, delegate to CSS service, allowing CSS to invoke your other cloud services.
  --migrateData
    optional    string    query    Whether to migrate data.
```

## Examples

1. Run `hcloud CSS UpdateInstance/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateInstance/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "cluster_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "agency": "value",
    "migrateData": "value"
  }
}
```

```bash
hcloud CSS UpdateInstance/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
