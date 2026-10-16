# ShowApp

This API is used to query details about an application.

- Service: CloudRTC (CloudRTC)
- API Version: v2
- Request: `GET /v2/apps/{{app_id}}`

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
hcloud CloudRTC ShowApp/v2 --cli-profile=profileName --app_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  app_name
    string    Application name.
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
  scope
    string    RTC coverage range.
    
    The options are as follows:
    
      - DOMESTIC: inside the Chinese mainland
      - OVERSEA: outside the Chinese mainland
      - GLOBAL: global
  tenant_name
    string    Account name.
  domain
    string    Domain name corresponding to the application.
  create_time
    string    Creation time, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
  authentication.enable
    boolean    Whether to enable or disable URL authentication.
  authentication.expire
    integer    Validity period of the signature for authenticating the connection to RTC. Unit: second. The default value is 300. The signature is generated based on app_key.
  authentication.app_key
    string    Application authentication key.
  authentication.update_time
    string    Update time of the application authentication, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
  callbacks.push_callback.url
    string    Callback notification URL, which must start with http:// or https:// and support POST.
  callbacks.push_callback.auth_key
    string    Callback key, which is used for authentication. If this parameter is not set or left empty, the authentication header field will not be added to the callback.
  callbacks.push_callback.notify_event_subscription.[N]
    array<string>    Cloud recording notification subscription message.
    
    The options are as follows:
    
    - **RECORD_NEW_FILE_START**: Recording started.
    
    - **RECORD_FILE_COMPLETE**: Recording file generated.
  callbacks.push_callback.update_time
    string    Update time, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
  callbacks.record_callback.url
    string    Callback notification URL, which must start with http:// or https:// and support POST.
  callbacks.record_callback.auth_key
    string    Callback key, which is used for authentication. If this parameter is not set or left empty, the authentication header field will not be added to the callback.
  callbacks.record_callback.notify_event_subscription.[N]
    array<string>    Cloud recording notification subscription message.
    
    The options are as follows:
    
    - **RECORD_NEW_FILE_START**: Recording started.
    
    - **RECORD_FILE_COMPLETE**: Recording file generated.
  callbacks.record_callback.update_time
    string    Update time, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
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
  "app_name": "example",
  "authentication": {
    "app_key": "12345ABCDEF12345",
    "enable": true,
    "expire": 300,
    "update_time": "2020-07-26T07:03:05.075Z"
  },
  "auto_record_mode": {
    "mode": "AUTO_RECORD_OFF",
    "update_time": "2020-07-26T07:53:05.075Z"
  },
  "callbacks": {
    "record_callback": {
      "auth_key": "78912374ae8cdb38",
      "update_time": "2020-07-26T07:53:05.075Z",
      "url": "http://mydomain.com"
    }
  },
  "create_time": "2020-07-26T07:03:05.075Z",
  "domain": "123456789abcdefghijklmno.rtc.huawei.com",
  "scope": "DOMESTIC",
  "state": {
    "state": "ACTIVATION",
    "update_time": "2020-07-26T07:03:05.075Z"
  },
  "tenant_name": "hwstaff_pub_videortc"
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
