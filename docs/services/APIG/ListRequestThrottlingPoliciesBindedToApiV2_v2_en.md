# ListRequestThrottlingPoliciesBindedToApiV2

This API is used to query the request throttling policies that have been bound to an API. Only one request throttling policy can be bound to an API in an environment.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/throttle-bindings/binded-throttles`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --api_id
    required    string    query    API ID.
  --env_id
    optional    string    query    Environment ID.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --throttle_id
    optional    string    query    Request throttling policy ID.
  --throttle_name
    optional    string    query    Request throttling policy name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListRequestThrottlingPoliciesBindedToApiV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListRequestThrottlingPoliciesBindedToApiV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "api_id": "value",
    "env_id": "value",
    "limit": 1,
    "offset": 1,
    "throttle_id": "value",
    "throttle_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListRequestThrottlingPoliciesBindedToApiV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  throttles.[N]
    array<string>    Request throttling policy list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "size": 1,
  "throttles": [
    {
      "api_call_limits": 800,
      "app_call_limits": 300,
      "bind_id": "3e06ac135e18477e918060d3c59d6f6a",
      "bind_num": 0,
      "bind_time": "2020-08-03T12:25:52Z",
      "create_time": "2020-07-31T08:44:02Z",
      "enable_adaptive_control": "FALSE",
      "env_name": "RELEASE",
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
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:throttle_name. Please refer to the support documentation"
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
  "error_code": "APIG.3002",
  "error_msg": "API 5f918d104dc84480a75166ba99efff21 does not exist"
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
