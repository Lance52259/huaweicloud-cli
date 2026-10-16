# UpdateBatchClustersTags

This API is used to add tags to or delete tags from a cluster in batches.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/{{resource_type}}/{{cluster_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster that you want to add tags to or delete tags from in batches.
  --resource_type
    required    string    path    Resource type. Currently, its value can only be **css-cluster**.
  --action
    required    string    body    Action type. This attribute is used to identify the required operation type.
    
    - **create**: Tags are added in batches.
    - **delete**: Tags are deleted in batches.
  --tags.[N].key
    required    string    body    Tag name.
  --tags.[N].value
    required    string    body    Tag value.
```

## Examples

1. Run `hcloud CSS UpdateBatchClustersTags/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateBatchClustersTags/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud CSS UpdateBatchClustersTags/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
