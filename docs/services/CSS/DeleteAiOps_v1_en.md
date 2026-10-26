# DeleteAiOps

This interface is used to delete a detection task record.

- Service: CSS (CSS)
- API Version: v1
- Request: `DELETE /v1.0/{{project_id}}/clusters/{{cluster_id}}/ai-ops/{{aiops_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --aiops_id
    required    string    path    Specifies the ID of a detection task.
  --cluster_id
    required    string    path    **Parameter Explanation**：
    Specifies the ID of the cluster on which the operation is performed. For details, see [Obtaining the Cluster ID] (css_03_0101.xml).
    **Constraints and limitations**：
    Not involved
    **Range of values**：
    Specifies the cluster ID.
    **Default value**：
    Not involved
```

## Examples

```bash
hcloud CSS DeleteAiOps/v1 --cli-profile=profileName --project_id=value --aiops_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
