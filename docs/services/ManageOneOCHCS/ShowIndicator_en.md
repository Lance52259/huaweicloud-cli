# ShowIndicator

Obtaining Monitoring Indicators

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/performance/v1/mgr-svc/indicators`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --[N]
    required    array<integer>    body    -
```

## Examples

1. Run `hcloud ManageOneOCHCS ShowIndicator --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowIndicator --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json

```

```bash
hcloud ManageOneOCHCS ShowIndicator --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "281479271743489": {
      "alarm_desc_en_us": null,
      "alarm_desc_zh_cn": null,
      "alarm_id": null,
      "data_type": "decimal",
      "data_unit": "%",
      "en_us": "NE CPU Usage",
      "group_en_us": "Device KPI",
      "group_zh_cn": "",
      "kpi": 1,
      "tag": "deviceBasic",
      "zh_cn": ""
    }
  },
  "error_code": 0,
  "error_msg": "Successful.",
  "status_code": 200
}
```

## Common Error Codes

No built-in error code data for this service.
