# UpdateAiOpsSetting

CSS provides the intelligent O&M function to periodically detect potential risks in clusters every day. This interface is used to set scheduled intelligent O&M detection.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/ai-ops/setting`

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
  --check_type
    required    string    body    **Parameter Explanation**：
    Detection type.
    **Constraints and limitations**：
    Not involved
    **Range of values**：
    - full_detection: full detection item.
    - unavailability_detection: cluster unavailability detection item.
    - partial_detection: Select some of the full detection items for detection. For specific detection items, set check_items.
    **Default value**：
    Not involved
  --period
    required    string    body    **Parameter Explanation**：
    Time automatically detected by the intelligent O&M. The value is in the format of time plus time zone, for example, 00:00 GMT+08:00.
    **Constraints and limitations**：
    Not involved
    **Range of values**：
    Not involved
    **Default value**：
    Not involved
  --check_items.[N]
    optional    array<string>    body    **Parameter Explanation**：
    Select some of the check items from the All check items list and enter the check item list.
    **Constraints and limitations**：
    This parameter is valid only when check_type is set to partial_detection.
    **Range of values**：
    Obtain the latest supported detection items from ShowAiOpsDetector and enter the ID string list of the detection items.
    **Default value**：
    Not involved
```

## Examples

1. Run `hcloud CSS UpdateAiOpsSetting/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateAiOpsSetting/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "check_items": [
      {}
    ],
    "check_type": "value",
    "period": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS UpdateAiOpsSetting/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
