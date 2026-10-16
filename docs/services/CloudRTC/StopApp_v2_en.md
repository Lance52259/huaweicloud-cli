# StopApp

Disables an application.

After the application is disabled, new rooms cannot be added or joined, and rooms that have been joined can still be used. The stream mixing and recording functions are also unavailable.

- Service: CloudRTC (CloudRTC)
- API Version: v2
- Request: `POST /v2/apps/{{app_id}}/disable`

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
```

## Examples

```bash
hcloud CloudRTC StopApp/v2 --cli-profile=profileName --app_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  app_id
    string    Application ID.
  state.state
    string    Status
    - ACTIVATION: enabled
    - DEACTIVATION: disabled
    - ARREARS: outstanding amount
    - DELETED: The task has been deleted.
  state.update_time
    string    Update time of the application authentication, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_id": "123456789abcdefghijklmno",
  "state": {
    "state": "DEACTIVATION",
    "update_time": "2020-07-26T07:03:05.075Z"
  }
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
