# ShowRecordCallback

This API is used to query the recording event callback configuration.

- Service: CloudRTC (CloudRTC)
- API Version: v2
- Request: `GET /v2/apps/{{app_id}}/record-callback`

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
hcloud CloudRTC ShowRecordCallback/v2 --cli-profile=profileName --app_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  app_id
    string    Application ID.
  record_callback.url
    string    Callback notification URL, which must start with http:// or https:// and support POST.
  record_callback.auth_key
    string    Callback key, which is used for authentication. If this parameter is not set or left empty, the authentication header field will not be added to the callback.
  record_callback.notify_event_subscription.[N]
    array<string>    Cloud recording notification subscription message.
    
    The options are as follows:
    
    - **RECORD_NEW_FILE_START**: Recording started.
    
    - **RECORD_FILE_COMPLETE**: Recording file generated.
  record_callback.update_time
    string    Update time, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_id": "123456789abcdefghijklmno",
  "record_callback": {
    "auth_key": "78912374ae8cdb38",
    "notify_event_subscription": [
      "RECORD_NEW_FILE_START",
      "RECORD_FILE_COMPLETE"
    ],
    "update_time": "2020-07-26T07:53:05.075Z",
    "url": "http://mydomain.com"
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
