# ShowDetailsOfRequestThrottlingPolicyV2

This API is used to query the details of a request throttling policy.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/throttles/{{throttle_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --throttle_id
    required    string    path    ID of a request throttle policy.
```

## Examples

```bash
hcloud ROMA ShowDetailsOfRequestThrottlingPolicyV2 --cli-profile=profileName --project_id=value --instance_id=value --throttle_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  api_call_limits
    integer    Maximum number of times an API can be accessed within a specified period. The value of this parameter cannot exceed the default limit 200 TPS. You can change the default limit to meet service requirements. The maximum value is 2,147,483,647. The value is a positive integer.
  app_call_limits
    integer    Maximum number of times the API can be accessed by an app within the same period. The value of this parameter must be less than that of user_call_limits. The maximum value is 2,147,483,647. The value is a positive integer.
  enable_adaptive_control
    string    Whether to enable dynamic request throttling.
     - TRUE
     - FALSE
    
     This parameter is currently not supported.
  ip_call_limits
    integer    Maximum number of times the API can be accessed by an IP address within the same period. The value of this parameter must be less than that of api_call_limits. The maximum value is 2,147,483,647. The value is a positive integer.
  name
    string    Request throttling policy name. The value contains 3 to 64 characters, including letters, digits, and underscores (_). It must start with a letter.
     > Characters must be in UTF-8 or Unicode format.
  remark
    string    Description of the request throttling policy, which can contain a maximum of 255 characters.
     > Characters must be encoded using UTF-8 or Unicode.
  time_interval
    integer    Period of time for limiting the number of API calls. This parameter applies with each of the preceding three API call limits. The maximum value is 2,147,483,647. The value is a positive integer.
  time_unit
    string    Time unit for limiting the number of API calls.
  type
    integer    Type of the request throttling policy.
     - 1: basic, limiting the maximum number of times a single API bound to the policy can be called within the specified period.
     - 2: shared, limiting the maximum number of times all APIs bound to the policy can be called within the specified period.
  user_call_limits
    integer    Maximum number of times the API can be accessed by a user within the same period. The value of this parameter must be less than or equal to that of api_call_limits. The maximum value is 2,147,483,647. The value is a positive integer. The site does not support user traffic limit. The input value is 0.
  bind_num
    integer    Number of APIs to which the request throttling policy has been bound.
  create_time
    string    Creation time.
  id
    string    Request throttling policy ID.
  is_inclu_special_throttle
    integer    Whether an excluded request throttling configuration has been created.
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
  "remark": "Throttling Policy 1",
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
