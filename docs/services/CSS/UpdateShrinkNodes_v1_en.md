# UpdateShrinkNodes

This API is used to scale in a cluster by removing a specified node.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/node/offline`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster you want to scale in.
  --shrink_nodes.[N]
    required    array<string>    body    ID of the node you want to remove from a cluster.
    
    Obtain the **ID** attribute in instances by referring to [Querying Cluster Details](ShowClusterDetail.xml).
  --agency_name
    optional    string    body    Delegate Name, delegate to CSS service, allowing CSS to invoke your other cloud services.
  --migrate_data
    optional    string    body    -
```

## Examples

1. Run `hcloud CSS UpdateShrinkNodes/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateShrinkNodes/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agency_name": "value",
    "migrate_data": "value",
    "shrink_nodes": [
      {}
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS UpdateShrinkNodes/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
