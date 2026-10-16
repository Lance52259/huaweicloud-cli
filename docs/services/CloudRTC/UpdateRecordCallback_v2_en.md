# UpdateRecordCallback

Configures a recording event callback.

When a subscribed event occurs in a task, the callback address configured through this API is used to receive a notification.

For details about the callback content, see [Value-added (Recording) Event Callback Notification Content](rtc_07_0021.xml).

- Service: CloudRTC (CloudRTC)
- API Version: v2
- Request: `PUT /v2/apps/{{app_id}}/record-callback`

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
  --url
    required    string    body    Callback notification URL, which must start with http:// or https:// and support POST.
  --auth_key
    optional    string    body    Callback key, which is used for authentication.
```

## Examples

1. Run `hcloud CloudRTC UpdateRecordCallback/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC UpdateRecordCallback/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "auth_key": "value",
    "url": "value"
  },
  "path": {
    "app_id": "value"
  }
}
```

```bash
hcloud CloudRTC UpdateRecordCallback/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
      "RECORD_FILE_COMPLETE",
      "RTC_USER_ROLE_CHANGED",
      "RTC_AUDIO_STREAM_OPEN",
      "RTC_AUDIO_STREAM_CLOSE",
      "RTC_VIDEO_STREAM_OPEN",
      "RTC_VIDEO_STREAM_CLOSE"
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
