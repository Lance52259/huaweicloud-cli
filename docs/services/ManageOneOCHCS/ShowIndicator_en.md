# ShowIndicator

Obtaining Monitoring Indicators

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /rest/performance/v1/mgr-svc/indicators`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --[N]
    required    array<integer>    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowIndicator --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowIndicator --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json

```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowIndicator --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
