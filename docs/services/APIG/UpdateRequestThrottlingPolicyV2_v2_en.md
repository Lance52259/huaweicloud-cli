# UpdateRequestThrottlingPolicyV2

This API is used to modify the information about a request throttling policy.

- Service: APIG (APIG)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/throttles/{{throttle_id}}`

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
  --api_call_limits
    required    integer    body    Maximum number of times an API can be accessed within a specified period. The value of this parameter cannot exceed the default limit 200 TPS. You can change the default limit to meet service requirements. The maximum value is 2,147,483,647. Enter a positive integer.
  --name
    required    string    body    Request throttling policy name. It can contain 3 to 64 characters, starting with a letter. Only letters, digits, and underscores (_) are allowed.
  --time_interval
    required    integer    body    Period of time for limiting the number of API calls. This parameter applies with each API call limit. The maximum value is 2,147,483,647. Enter a positive integer.
  --time_unit
    required    string    body    Time unit for limiting the number of API calls.
  --app_call_limits
    optional    integer    body    Maximum number of times the API can be accessed by an app within the same period. The value of this parameter cannot exceed the user call limit. The maximum value is 2,147,483,647. Enter a positive integer.
  --enable_adaptive_control
    optional    string    body    Indicates whether to enable dynamic request throttling.
    - TRUE
    - FALSE
    
    Currently, this parameter is not supported.
  --ip_call_limits
    optional    integer    body    Maximum number of times the API can be accessed by an IP address within the same period. The value of this parameter cannot exceed the API call limit. The maximum value is 2,147,483,647. Enter a positive integer.
  --remark
    optional    string    body    Description of the request throttling policy, which can contain a maximum of 255 characters.
  --type
    optional    integer    body    Type of the request throttling policy.
    - 1: API-based, limiting the maximum number of times a single API bound to the policy can be called within the specified period.
    - 2: API-shared, limiting the maximum number of times all APIs bound to the policy can be called within the specified period.
  --user_call_limits
    optional    integer    body    Maximum number of times the API can be accessed by a user within the same period. The value of this parameter cannot exceed the Max. API Requests. The maximum value is 2,147,483,647. Enter a positive integer.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG UpdateRequestThrottlingPolicyV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG UpdateRequestThrottlingPolicyV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_call_limits": 800,
    "app_call_limits": 300,
    "enable_adaptive_control": false,
    "ip_call_limits": 600,
    "name": "throttleName",
    "remark": "Total: 800 calls/second; user: 500 calls/second; app: 300 calls/second; IP address: 600 calls/second",
    "time_interval": 1,
    "time_unit": "SECOND",
    "type": 1,
    "user_call_limits": 500
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "throttle_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG UpdateRequestThrottlingPolicyV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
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
