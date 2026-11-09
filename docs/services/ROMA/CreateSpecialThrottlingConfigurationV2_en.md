# CreateSpecialThrottlingConfigurationV2

A request throttling policy controls the maximum number of times an API can be accessed within a specified period and the maximum numbers of times the API can be accessed by a tenant or an app within the same period.

 When necessary, you can create an excluded request throttling configuration to specify the threshold of API calls for a specific app. For example, after you set the API call threshold for all apps to 500 calls/minute, you can specify the API call threshold of app 1 as 800 calls/minute.

 You can add excluded apps or tenants to a request throttling policy.


- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/throttles/{{throttle_id}}/throttle-specials`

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
  --call_limits
    required    integer    body    Maximum number of times that a special object can access an API within the throttling period.
  --object_id
    required    string    body    ID of a special app[ or account ID of a special tenant](tag:hws;hws_hk;hcs;fcs;g42;).
  --object_type
    required    string    body    Excluded object type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateSpecialThrottlingConfigurationV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateSpecialThrottlingConfigurationV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "call_limits": 150,
    "object_id": "98efd77d10b54eca8170ed30a4a286a4",
    "object_type": "APP"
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
hcloud ROMA CreateSpecialThrottlingConfigurationV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  app_id
    string    ID of the app to which the excluded request throttling configuration applies.
  app_name
    string    Name of the app to which the excluded request throttling configuration applies.
  apply_time
    string    Time when the excluded request throttling configuration is created.
  call_limits
    integer    Maximum number of times the excluded object can access an API within the throttling period.
  id
    string    Excluded request throttling configuration ID.
  object_id
    string    ID of an object specified in the excluded request throttling configuration.
  object_name
    string    Name of an app or a tenant to which the excluded request throttling configuration applies. ID of an app or a tenant to which the excluded request throttling configuration applies.
  object_type
    string    Excluded object type, which can be APP or USER.
  throttle_id
    string    Request throttling policy ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "app_id": "356de8eb7a8742168586e5daf5339965",
  "app_name": "app_demo",
  "apply_time": "2020-08-04T02:40:56.717710961Z",
  "call_limits": 150,
  "id": "a3e9ff8db55544ed9db91d8b048770c0",
  "object_id": "356de8eb7a8742168586e5daf5339965",
  "object_name": "app_demo",
  "object_type": "APP",
  "throttle_id": "3437448ad06f4e0c91a224183116e965"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2003",
  "error_msg": "The parameter value is too large,parameterName:call_limits. Please refer to the support documentation"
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
  "error_code": "APIG.3004",
  "error_msg": "App 356de8eb7a8742168586e5daf5339965 does not exist"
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
