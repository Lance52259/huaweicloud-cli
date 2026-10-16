# CreateReportCustomEvent

Tenants can integrate self-developed monitoring systems into the COC in a standard manner. After the integration, alarms are reported to the COC alarm center in a standard format.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/event/huawei/custom/{{integration_key}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --integration_key
    required    string    path    integration ID
  --alarmDesc
    required    string    body    Alarm Description
  --alarmId
    required    string    body    alarm id
  --alarmLevel
    required    string    body    Alarm severity. The value can be Critical, Major, Minor, or Info.
  --alarmName
    required    string    body    Alarm Name
  --alarmSource
    required    string    body    Alarm Sources
  --nameSpace
    required    string    body    nameSpace
  --time
    required    integer    body    Alarm Occurrence Time
  --URL
    optional    string    body    Original Alarm URL
  --additional
    optional    object    body    Additional alarm information
  --alarmStatus
    optional    string    body    Indicates the alarm status. The value can be alarm (alarm) or ok (cleared).
  --applicationId
    optional    string    body    Application ID
  --regionId
    optional    string    body    Alarm Occurrence Area
  --resourceId
    optional    string    body    Resource ID
  --resourceName
    optional    string    body    Resource name
```

## Examples

1. Run `hcloud COC CreateReportCustomEvent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CreateReportCustomEvent --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "URL": "value",
    "additional": "value",
    "alarmDesc": "value",
    "alarmId": "value",
    "alarmLevel": "value",
    "alarmName": "value",
    "alarmSource": "value",
    "alarmStatus": "value",
    "applicationId": "value",
    "nameSpace": "value",
    "regionId": "value",
    "resourceId": "value",
    "resourceName": "value",
    "time": 1
  },
  "path": {
    "integration_key": "value"
  }
}
```

```bash
hcloud COC CreateReportCustomEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  provider_code
    string    Provider code
  error_code
    string    The response code, range 0000~9999, the value is 0 in normal cases
  error_msg
    string    Description of the request response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
