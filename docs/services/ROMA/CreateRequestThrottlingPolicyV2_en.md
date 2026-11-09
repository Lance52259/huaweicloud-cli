# CreateRequestThrottlingPolicyV2

After an API goes online, the system attaches a request throttling policy to it by default. The API provider can change the request throttling policy based on the service capabilities and load of the API. A request throttling policy restricts the maximum number of times an API can be called within a specified period.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/throttles`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --api_call_limits
    required    integer    body    Maximum number of times an API can be accessed within a specified period. The value of this parameter cannot exceed the default limit 200 TPS. You can change the default limit to meet service requirements. The maximum value is 2,147,483,647. The value is a positive integer.
  --name
    required    string    body    Request throttling policy name. The value contains 3 to 64 characters, including letters, digits, and underscores (_). It must start with a letter.
     > Characters must be in UTF-8 or Unicode format.
  --time_interval
    required    integer    body    Period of time for limiting the number of API calls. This parameter applies with each of the preceding three API call limits. The maximum value is 2,147,483,647. The value is a positive integer.
  --time_unit
    required    string    body    Time unit for limiting the number of API calls.
  --app_call_limits
    optional    integer    body    Maximum number of times the API can be accessed by an app within the same period. The value of this parameter must be less than that of user_call_limits. The maximum value is 2,147,483,647. The value is a positive integer.
  --enable_adaptive_control
    optional    string    body    Whether to enable dynamic request throttling.
     - TRUE
     - FALSE
    
     This parameter is currently not supported.
  --ip_call_limits
    optional    integer    body    Maximum number of times the API can be accessed by an IP address within the same period. The value of this parameter must be less than that of api_call_limits. The maximum value is 2,147,483,647. The value is a positive integer.
  --remark
    optional    string    body    Description of the request throttling policy, which can contain a maximum of 255 characters.
     > Characters must be encoded using UTF-8 or Unicode.
  --type
    optional    integer    body    Type of the request throttling policy.
     - 1: basic, limiting the maximum number of times a single API bound to the policy can be called within the specified period.
     - 2: shared, limiting the maximum number of times all APIs bound to the policy can be called within the specified period.
  --user_call_limits
    optional    integer    body    Maximum number of times the API can be accessed by a user within the same period. The value of this parameter must be less than or equal to that of api_call_limits. The maximum value is 2,147,483,647. The value is a positive integer. The site does not support user traffic limit. The input value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateRequestThrottlingPolicyV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateRequestThrottlingPolicyV2 --skeleton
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
    "remark": "API每秒800次，用户500次，APP300次，IP600次",
    "time_interval": 1,
    "time_unit": "SECOND",
    "type": 1,
    "user_call_limits": 500
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA CreateRequestThrottlingPolicyV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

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
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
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
