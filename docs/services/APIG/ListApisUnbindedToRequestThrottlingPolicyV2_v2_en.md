# ListApisUnbindedToRequestThrottlingPolicyV2

This API is used to query the self-developed APIs to which a request throttling policy has not been bound. Only published APIs will be displayed.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/throttle-bindings/unbinded-apis`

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
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --tags
    optional    string    query    API tag. Multiple API tags can be specified. The relationship between multiple parameter values is OR. If this parameter is not specified, no filtering tag is specified. If this parameter is set to #no_tags#, APIs without tags are filtered.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListApisUnbindedToRequestThrottlingPolicyV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListApisUnbindedToRequestThrottlingPolicyV2/v2 --skeleton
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
    "tags": "value",
    "throttle_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListApisUnbindedToRequestThrottlingPolicyV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Binding time.
  apis.[N].auth_type
    string    API authentication mode. Options:
    - NONE: no authentication
    - APP: App authentication
    - IAM: IAM authentication
    - AUTHORIZER: Custom authentication
  apis.[N].group_id
    string    ID of the API group to which the API belongs.
  apis.[N].group_name
    string    Name of the API group to which the API belongs.
  apis.[N].id
    string    API ID.
  apis.[N].name
    string    API name.
  apis.[N].publish_id
    string    API publication record ID.
  apis.[N].remark
    string    API description.
  apis.[N].req_method
    string    Request method.
  apis.[N].req_uri
    string    Access address of the API.
  apis.[N].run_env_id
    string    ID of the environment in which the API has been published.
  apis.[N].run_env_name
    string    Name of the environment in which the API has been published.
  apis.[N].tags.[N]
    array<string>    Tags bound to the API. The default quota is 10. You can contact technical support to adjust the quota.
  apis.[N].throttle_apply_id
    string    ID of a request throttling policy binding record.
  apis.[N].throttle_name
    string    Name of the request throttling policy bound to the API.
  apis.[N].type
    integer    API type.
    - 1: Public API
    - 2: Private API
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apis": [
    {
      "auth_type": "IAM",
      "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
      "group_name": "api_group_001",
      "id": "3a955b791bd24b1c9cd94c745f8d1aad",
      "name": "Api_mock",
      "publish_id": "9f27d1dc4f4242a9abf88e563dbfc33d",
      "remark": "Mock backend API",
      "req_uri": "/test/mock",
      "run_env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "run_env_name": "RELEASE",
      "type": 1
    },
    {
      "auth_type": "APP",
      "group_id": "d7d0b9a54469424f942e16a6b6026936",
      "group_name": "APIGroup_d00511069",
      "id": "9e07bc00a1864ab4aafd4a23d19dd1c2",
      "name": "API_nevj",
      "publish_id": "0c613568c8644a1b92172156f77a5759",
      "req_uri": "/fdasf",
      "run_env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "run_env_name": "RELEASE",
      "type": 1
    }
  ],
  "size": 2,
  "total": 2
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
