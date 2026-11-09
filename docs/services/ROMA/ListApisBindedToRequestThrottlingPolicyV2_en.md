# ListApisBindedToRequestThrottlingPolicyV2

This API is used to query the APIs to which a specified request throttling policy has been bound.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/throttle-bindings/binded-apis`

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
    required    string    query    Request throttling policy ID.
  --api_id
    optional    string    query    API ID.
  --api_name
    optional    string    query    API name.
  --env_id
    optional    string    query    Environment ID.
  --group_id
    optional    string    query    API group ID.
  --limit
    optional    integer    query    Number of items displayed on each page.
  --offset
    optional    integer    query    Offset from which the query starts. If the offset is less than 0, the value is automatically converted to 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListApisBindedToRequestThrottlingPolicyV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListApisBindedToRequestThrottlingPolicyV2 --skeleton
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
    "api_name": "value",
    "env_id": "value",
    "group_id": "value",
    "limit": 1,
    "offset": 1,
    "throttle_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListApisBindedToRequestThrottlingPolicyV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  apis.[N].apply_time
    string    Time when the request throttling policy is bound to the API.
  apis.[N].throttle_apply_id
    string    Binding record ID.
  apis.[N].throttle_name
    string    Name of the request throttling policy bound to the API.
  apis.[N].type
    integer    API type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apis": [
    {
      "apply_time": "2020-08-03T12:25:52Z",
      "auth_type": "APP",
      "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
      "group_name": "api_group_001",
      "id": "5f918d104dc84480a75166ba99efff21",
      "name": "Api_http",
      "publish_id": "40e7162dc6b94bbbbb1a60d2a24b1b0c",
      "remark": "Web backend Api",
      "req_uri": "/test/http",
      "run_env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "run_env_name": "RELEASE",
      "throttle_apply_id": "3e06ac135e18477e918060d3c59d6f6a",
      "throttle_name": "throttle_demo",
      "type": 1
    }
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:throttle_id. Please refer to the support documentation"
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
