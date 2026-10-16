# CloseAiOpsSetting

CSS provides the intelligent O&M function to periodically detect potential risks in clusters every day. This interface is used to disable scheduled intelligent O&M detection.

- Service: CSS (CSS)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/clusters/{{cluster_id}}/ai-ops/close`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
hcloud CSS CloseAiOpsSetting/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
