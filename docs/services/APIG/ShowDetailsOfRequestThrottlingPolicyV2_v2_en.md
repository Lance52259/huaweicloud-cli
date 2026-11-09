# ShowDetailsOfRequestThrottlingPolicyV2

This API is used to query the details of a request throttling policy.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/throttles/{{throttle_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --throttle_id
    required    string    path    Request throttling policy ID.
```

## Examples

```bash
hcloud APIG ShowDetailsOfRequestThrottlingPolicyV2/v2 --cli-profile=profileName --project_id=value --instance_id=value --throttle_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  api_call_limits
    integer    Maximum number of times an API can be accessed within a specified period. The value of this parameter cannot exceed the default limit 200 TPS. You can change the default limit to meet service requirements. The maximum value is 2,147,483,647. Enter a positive integer.
  app_call_limits
    integer    Maximum number of times the API can be accessed by an app within the same period. The value of this parameter cannot exceed the user call limit. The maximum value is 2,147,483,647. Enter a positive integer.
  enable_adaptive_control
    string    Indicates whether to enable dynamic request throttling.
    - TRUE
    - FALSE
    
    Currently, this parameter is not supported.
  ip_call_limits
    integer    Maximum number of times the API can be accessed by an IP address within the same period. The value of this parameter cannot exceed the API call limit. The maximum value is 2,147,483,647. Enter a positive integer.
  name
    string    Request throttling policy name. It can contain 3 to 64 characters, starting with a letter. Only letters, digits, and underscores (_) are allowed.
  remark
    string    Description of the request throttling policy, which can contain a maximum of 255 characters.
  time_interval
    integer    Period of time for limiting the number of API calls. This parameter applies with each API call limit. The maximum value is 2,147,483,647. Enter a positive integer.
  time_unit
    string    Time unit for limiting the number of API calls.
  type
    integer    Type of the request throttling policy.
    - 1: API-based, limiting the maximum number of times a single API bound to the policy can be called within the specified period.
    - 2: API-shared, limiting the maximum number of times all APIs bound to the policy can be called within the specified period.
  user_call_limits
    integer    Maximum number of times the API can be accessed by a user within the same period. The value of this parameter cannot exceed the Max. API Requests. The maximum value is 2,147,483,647. Enter a positive integer.
  bind_num
    integer    Number of APIs to which the request throttling policy has been bound.
  create_time
    string    Creation time.
  id
    string    Request throttling policy ID.
  is_inclu_special_throttle
    integer    Indicates whether an excluded request throttling configuration has been created.
    - 1: yes
    - 2: no
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "api_call_limits": 800,
  "app_call_limits": 300,
  "bind_num": 0,
  "create_time": "2020-07-31T08:44:02.205366118Z",
  "enable_adaptive_control": "FALSE",
  "id": "3437448ad06f4e0c91a224183116e965",
  "ip_call_limits": 600,
  "is_inclu_special_throttle": 2,
  "name": "throttle_demo",
  "remark": "Total: 800 calls/second; user: 500 calls/second; app: 300 calls/second; IP address: 600 calls/second",
  "time_interval": 1,
  "time_unit": "SECOND",
  "type": 1,
  "user_call_limits": 500
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3005",
  "error_msg": "Request throttling policy 3437448ad06f4e0c91a224183116e965 does not exist"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
