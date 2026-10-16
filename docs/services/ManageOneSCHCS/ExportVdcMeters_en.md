# ExportVdcMeters

Export the VDC metering information as a VDC administrator.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/metering/v3.0/vdcs/{{vdc_id}}/meters/export`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Language information.
  --vdc_id
    required    string    path    VDC ID.
  --endTime
    required    string    body    End time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --history
    required    boolean    body    Type of the exported resource. The value can be true (deleted) or false (in use).
  --locale
    required    string    body    Language displayed on the GUI. The value can be zh_CN (Chinese) or en_US (English).
  --startTime
    required    string    body    Start time. The value is a local time in the format of yyyy-mm-dd hh:mm:ss.
  --timeZone
    required    string    body    Time zone information.
  --atomRange
    optional    string    body    Range of atomic metering data to be exported. The value can be list or all.
  --azId
    optional    string    body    AZ ID.
  --flavorRange
    optional    string    body    Scope of the exported metering data. The value can be list or all.
  --regionId
    optional    string    body    Region ID.
  --resourceIds.[N]
    optional    array<string>    body    Resource ID, which is used to export selected resources. By default, all resources are exported. When exporting the metering details of a tenant, you need to specify the tenant ID and ensure that the number of tenants does not exceed 50.
  --resourceName
    optional    string    body    Resource name. Fuzzy query is supported.
  --resourceType
    optional    string    body    Resource type. This parameter is used when you export the resource metering details.
```

## Examples

1. Run `hcloud ManageOneSCHCS ExportVdcMeters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ExportVdcMeters --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "atomRange": "value",
    "azId": "value",
    "endTime": "value",
    "flavorRange": "value",
    "history": true,
    "locale": "value",
    "regionId": "value",
    "resourceIds": [
      {}
    ],
    "resourceName": "value",
    "resourceType": "value",
    "startTime": "value",
    "timeZone": "value"
  },
  "path": {
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ExportVdcMeters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "0",
  "fileName": "--report--meter--VDC_USED_TOTAL_METER_2018-08-21_19-47-03_3BA885BC85A4BFF46C254793FBB966F5_ZH.xlsx",
  "message": "meter export is starting."
}
```

## Common Error Codes

No built-in error code data for this service.
