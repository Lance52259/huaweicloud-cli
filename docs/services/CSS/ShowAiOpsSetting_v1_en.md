# ShowAiOpsSetting

CSS provides the intelligent O&M function to periodically detect potential risks in clusters every day. This interface is used to obtain the scheduled detection settings of intelligent O&M.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/ai-ops/setting`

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
hcloud CSS ShowAiOpsSetting/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  check_type
    string    **Constraints and limitations**：
    Detection type.
    **Range of values**：
    - full_detection: full detection item.
    - unavailability_detection: cluster unavailability detection item.
    - partial_detection: Select some of the full detection items for detection. For specific detection items, set check_items.
  check_items.[N]
    array<string>    **Constraints and limitations**：
    Select some of the check items from the Full check item list. This parameter is valid only when check_type is set to partial_detection.
    **Range of values**：
    Not involved
  period
    string    **Constraints and limitations**：
    Time automatically detected by the intelligent O&M. The value is in the format of time plus time zone, for example, 00:00 GMT+08:00.
    **Range of values**：
    Not involved
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_items": [
    "nodeDiskCheck",
    "dataNodeDiskBalanceCheck"
  ],
  "check_type": "full_detection",
  "period": "23:00 GMT+08:00"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
