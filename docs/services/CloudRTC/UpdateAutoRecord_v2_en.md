# UpdateAutoRecord

This API is used to update the automatic recording configuration. Tenants can enable or disable automatic single-stream recording on demands.

- Service: CloudRTC (CloudRTC)
- API Version: v2
- Request: `PUT /v2/apps/{{app_id}}/auto-record-mode`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Project-Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --app_id
    required    string    path    Application ID.
  --mode
    required    string    body    Recording mode.
    - AUTO_RECORD_OFF: Automatic recording is disabled.
    - AUTO_INDIVIDUAL_RECORD: Enable single-stream automatic recording. In this case, record_rule_id must be not empty.
  --record_rule_id
    optional    string    body    Recording rule ID.
```

## Examples

1. Run `hcloud CloudRTC UpdateAutoRecord/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC UpdateAutoRecord/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "mode": "value",
    "record_rule_id": "value"
  },
  "path": {
    "app_id": "value"
  }
}
```

```bash
hcloud CloudRTC UpdateAutoRecord/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  app_id
    string    Application ID.
  auto_record_mode.mode
    string    Recording mode.
    - AUTO_RECORD_OFF: Automatic recording is disabled.
    - AUTO_INDIVIDUAL_RECORD: Automatic recording is enabled for single streams. In this case, record_rule_id must not be left empty.
  auto_record_mode.record_rule_id
    string    Recording rule ID.
  auto_record_mode.update_time
    string    Update time, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_id": "123456789abcdefghijklmno",
  "auto_record_mode": {
    "mode": "AUTO_RECORD_OFF",
    "update_time": "2020-07-26T07:53:05.075Z"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "RTC.00001003",
  "error_msg": "InvalidParameterValue"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "RTC.00002xxx",
  "error_msg": "InternalError"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
