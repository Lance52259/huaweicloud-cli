# ListApisV2

This API is used to query APIs and return their details and publication information. Backend information and request parameters of the APIs will not be returned.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --auth_type
    optional    string    query    Authorization type.
    - NONE: no authentication
    - APP: App authentication
    - IAM: IAM authentication
    - AUTHORIZER: Custom authentication
  --env_id
    optional    string    query    ID of the environment in which the API has been published.
  --group_id
    optional    string    query    API group ID.
  --id
    optional    string    query    API ID.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --name
    optional    string    query    API name.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --precise_search
    optional    string    query    Parameter name (name or req_uri) for exact matching.
  --req_method
    optional    string    query    Request method.
  --req_protocol
    optional    string    query    Request protocol.
  --req_uri
    optional    string    query    Request path.
  --return_data_mode
    optional    string    query    Additional information to be included in the returned API details. Separate multiple parameters with commas (,). "brief" does not take effect when used with any "include" parameters.
    Currently, only brief, include_group, and include_group_backend are supported.
    brief: default, indicating that no additional information will be included.
    include_group: The return result will include api_group_info.
    include_group_backend: The return result will include backend_api.
  --tags
    optional    string    query    API tag. Multiple API tags can be specified. The relationship between multiple parameter values is OR. If this parameter is not specified, no filtering tag is specified. If this parameter is set to #no_tags#, APIs without tags are filtered.
  --type
    optional    integer    query    API type.
    - 1: Public API
    - 2: Private API
  --vpc_channel_name
    optional    string    query    Load balance channel name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListApisV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListApisV2/v2 --skeleton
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
    "auth_type": "value",
    "env_id": "value",
    "group_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "precise_search": "value",
    "req_method": "value",
    "req_protocol": "value",
    "req_uri": "value",
    "return_data_mode": "value",
    "tags": "value",
    "type": 1,
    "vpc_channel_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListApisV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  apis.[N]
    array<string>    API list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apis": [
    {
      "arrange_necessary": 2,
      "auth_opt": {
        "app_code_auth_type": "DISABLE"
      },
      "auth_type": "AUTHORIZER",
      "authorizer_id": "8d0443832a194eaa84244e0c1c1912ac",
      "backend_type": "HTTP",
      "cors": false,
      "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
      "group_name": "api_group_001",
      "group_version": "V1",
      "id": "5f918d104dc84480a75166ba99efff21",
      "match_mode": "NORMAL",
      "name": "Api_http",
      "register_time": "2020-07-31T12:42:51Z",
      "remark": "Web backend API",
      "req_method": "GET",
      "req_protocol": "HTTPS",
      "req_uri": "/test/http",
      "sampling_param": "10",
      "sampling_strategy": "RATE",
      "status": 1,
      "tags": [
        "webApi"
      ],
      "trace_enabled": true,
      "type": 1,
      "update_time": "2020-08-02T16:32:47.046289Z",
      "version": "V0.0.1"
    },
    {
      "auth_opt": {
        "auth_code_auth_type": "DISABLE"
      },
      "auth_type": "IAM",
      "backend_type": "MOCK",
      "cors": false,
      "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
      "group_name": "api_group_001",
      "group_version": "V1",
      "id": "3a955b791bd24b1c9cd94c745f8d1aad",
      "match_mode": "SWA",
      "name": "Api_mock",
      "register_time": "2020-08-02T15:56:52Z",
      "remark": "Mock backend API",
      "req_method": "GET",
      "req_protocol": "HTTPS",
      "req_uri": "/test/mock",
      "result_failure_sample": "Example failure response",
      "result_normal_sample": "Example success response",
      "status": 1,
      "tags": [
        "mockApi"
      ],
      "type": 1,
      "update_time": "2020-08-02T15:56:52Z",
      "version": "V0.0.1"
    },
    {
      "arrange_necessary": 2,
      "auth_opt": {
        "auth_code_auth_type": "DISABLE"
      },
      "auth_type": "APP",
      "backend_type": "FUNCTION",
      "cors": false,
      "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
      "group_name": "api_group_001",
      "group_version": "V1",
      "id": "abd9c4b2ff974888b0ba79be7e6b2763",
      "match_mode": "NORMAL",
      "name": "Api_function",
      "register_time": "2020-08-02T15:36:19Z",
      "remark": "FunctionGraph backend API",
      "req_method": "GET",
      "req_protocol": "HTTPS",
      "req_uri": "/test/function",
      "status": 1,
      "tags": [
        "functionApi"
      ],
      "type": 1,
      "update_time": "2020-08-02T15:47:53.499266Z",
      "version": "V0.0.1"
    }
  ],
  "size": 3,
  "total": 3
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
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
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
