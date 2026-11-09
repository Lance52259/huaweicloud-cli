# ListSignatureKeysBindedToApiV2

This API is used to query the signature keys that have been bound to a specified API. Only one signature key can be bound to an API in an environment.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/sign-bindings/binded-signs`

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
  --sign_id
    optional    string    query    Signature key ID.
  --sign_name
    optional    string    query    Signature key name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListSignatureKeysBindedToApiV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListSignatureKeysBindedToApiV2/v2 --skeleton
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
    "sign_id": "value",
    "sign_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListSignatureKeysBindedToApiV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  bindings.[N]
    array<string>    APIs bound to the signature key.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bindings": [
    {
      "api_id": "5f918d104dc84480a75166ba99efff21",
      "api_name": "Api_http",
      "api_remark": "Web backend API",
      "api_type": 1,
      "binding_time": "2020-08-03T04:00:11Z",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE",
      "group_name": "api_group_001",
      "id": "25082bd52f74442bb1d273993d567938",
      "sign_id": "0b0e8f456b8742218af75f945307173c",
      "sign_key": "a071a20d460a4f639a636c3d7e3d8163",
      "sign_name": "signature_demo",
      "sign_secret": "dc0************2b3"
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
  "error_msg": "Invalid parameter value,parameterName:api_name. Please refer to the support documentation"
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
