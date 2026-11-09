# CreateSpecialThrottlingConfigurationV2

A request throttling policy controls the maximum number of times an API can be accessed within a specified period and the maximum numbers of times the API can be accessed by a tenant or an app within the same period.

If necessary, you can create an excluded request throttling configuration to specify the threshold of API calls for a specific app. For example, if you set the API call threshold for all apps to 500 calls/minute, you can specify the API call threshold of app 1 as 800 calls/minute.

You can add excluded apps or tenants to a request throttling policy.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/throttles/{{throttle_id}}/throttle-specials`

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
  --call_limits
    required    integer    body    Maximum number of times an excluded object can access an API within the throttling period.
  --object_id
    required    string    body    Excluded app ID or account ID.
  --object_type
    required    string    body    Excluded object type.
    - APP: Excluded app
    - USER: Excluded tenant
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG CreateSpecialThrottlingConfigurationV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG CreateSpecialThrottlingConfigurationV2/v2 --skeleton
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
hcloud APIG CreateSpecialThrottlingConfigurationV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  app_id
    string    App ID.
  app_name
    string    App name.
  apply_time
    string    Throttling period.
  call_limits
    integer    Maximum number of times an excluded object can access an API within the throttling period.
  id
    string    Excluded configuration ID.
  object_id
    string    ID of an object specified in the excluded configuration.
  object_name
    string    Name of an app or a tenant to which the excluded configuration applies.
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
