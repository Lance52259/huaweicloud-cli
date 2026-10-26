# ListApps

This API is used to list applications.

- Service: CloudRTC (CloudRTC)
- API Version: v2
- Request: `GET /v2/apps`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Project-Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --limit
    optional    integer    query    Number of records on each page. The value ranges from 1 to 100. The default value is 100.
  --offset
    optional    integer    query    Start number of the query result, indicating the page number. The default value is 0.
  --state
    optional    string    query    Application status. The options are as follows:
    - ACTIVATION: The application is enabled.
    - DEACTIVATION: The application is disabled.
    - ARREARS: The application is in arrears.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudRTC ListApps/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudRTC ListApps/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "state": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudRTC ListApps/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of applications.
  apps.[N].app_name
    string    Application name.
  apps.[N].app_id
    string    Application ID.
  apps.[N].state.state
    string    Status
    - ACTIVATION: enabled
    - DEACTIVATION: disabled
    - ARREARS: outstanding amount
    - DELETED: The task has been deleted.
  apps.[N].state.update_time
    string    Update time of the application authentication, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
  apps.[N].scope
    string    RTC coverage range.
    
    The options are as follows:
    
      - DOMESTIC: inside the Chinese mainland
      - OVERSEA: outside the Chinese mainland
      - GLOBAL: global
  apps.[N].tenant_name
    string    Account name.
  apps.[N].domain
    string    Domain name corresponding to the application.
  apps.[N].create_time
    string    Creation time, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
  apps.[N].authentication.enable
    boolean    Whether to enable or disable URL authentication.
  apps.[N].authentication.expire
    integer    Validity period of the signature for authenticating the connection to RTC. Unit: second. The default value is 300. The signature is generated based on app_key.
  apps.[N].authentication.app_key
    string    Application authentication key.
  apps.[N].authentication.update_time
    string    Update time of the application authentication, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
  apps.[N].callbacks.push_callback.url
    string    Callback notification URL, which must start with http:// or https:// and support POST.
  apps.[N].callbacks.push_callback.auth_key
    string    Callback key, which is used for authentication. If this parameter is not set or left empty, the authentication header field will not be added to the callback.
  apps.[N].callbacks.push_callback.notify_event_subscription.[N]
    array<string>    Cloud recording notification subscription message.
    
    The options are as follows:
    
    - **RECORD_NEW_FILE_START**: Recording started.
    
    - **RECORD_FILE_COMPLETE**: Recording file generated.
  apps.[N].callbacks.push_callback.update_time
    string    Update time, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
  apps.[N].callbacks.record_callback.url
    string    Callback notification URL, which must start with http:// or https:// and support POST.
  apps.[N].callbacks.record_callback.auth_key
    string    Callback key, which is used for authentication. If this parameter is not set or left empty, the authentication header field will not be added to the callback.
  apps.[N].callbacks.record_callback.notify_event_subscription.[N]
    array<string>    Cloud recording notification subscription message.
    
    The options are as follows:
    
    - **RECORD_NEW_FILE_START**: Recording started.
    
    - **RECORD_FILE_COMPLETE**: Recording file generated.
  apps.[N].callbacks.record_callback.update_time
    string    Update time, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
  apps.[N].auto_record_mode.mode
    string    Recording mode.
    - AUTO_RECORD_OFF: Automatic recording is disabled.
    - AUTO_INDIVIDUAL_RECORD: Automatic recording is enabled for single streams. In this case, record_rule_id must not be left empty.
  apps.[N].auto_record_mode.record_rule_id
    string    Recording rule ID.
  apps.[N].auto_record_mode.update_time
    string    Update time, for example, 2006-01-02T15:04:05.075Z. The time zone is UTC.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apps": [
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
        "push_callback": {
          "auth_key": "",
          "update_time": "",
          "url": ""
        },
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
  ],
  "count": 1
}
```
### Error response example (HTTP 400)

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
