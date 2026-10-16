# ListAtomMeters

Query metering metric information.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/metering/v3.0/metrics/atom`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Language information.
  --end_time
    required    string    body    End time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --local
    required    string    body    Language displayed on the GUI. The value can be zh_CN (Chinese) or en_US (English).
  --resource_type
    required    string    body    Resource type.
  --start_time
    required    string    body    Start time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --tenant_id
    required    string    body    Tenant ID.
  --tenant_type
    required    string    body    Tenant type. The value can be upperVDC, delUpperVDC, resTenant, delResTenant, vdcMgmt, delVdcMgmt, project, and enterProj.
  --time_zone
    required    string    body    Time zone information.
  --az_id
    optional    string    body    AZ ID.
  --limit
    optional    integer    body    Maximum number of items displayed on each page. The value ranges from 1 to 100.
  --region_id
    optional    string    body    Region ID.
  --sort_dir
    optional    string    body    Sorting mode. The value can be asc or desc. The default value is asc.
  --sort_key
    optional    string    body    Sorting field, which can be meterName, value, and charge. The default value is meterName.
  --start
    optional    integer    body    Start position for pagination query. The default value is 0. The value ranges from 0 to 2147483646.
```

## Examples

1. Run `hcloud ManageOneSCHCS ListAtomMeters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListAtomMeters --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "az_id": "value",
    "end_time": "value",
    "limit": 1,
    "local": "value",
    "region_id": "value",
    "resource_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1,
    "start_time": "value",
    "tenant_id": "value",
    "tenant_type": "value",
    "time_zone": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListAtomMeters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "charge": "752334.370551",
  "currency": "AED",
  "statistics": [
    {
      "charge": "0.000000",
      "meterId": "8073487c-0451-4368-9458-86bb9f33d442",
      "meterKey": "EVS-DISK",
      "meterName": "EVS-Capacity-SATA1(SATA1)",
      "meterUnit": "GB-hour",
      "time": "0",
      "value": "14329.04"
    },
    {
      "charge": "122783.577776",
      "meterId": "9adf9f61-3bb1-4a8e-a09f-bdc606275373",
      "meterKey": "EVS-DISK",
      "meterName": "EVS-Capacity-None",
      "meterUnit": "GB-hour",
      "time": "0",
      "value": "127304.93"
    }
  ],
  "total": 5
}
```

## Common Error Codes

No built-in error code data for this service.
