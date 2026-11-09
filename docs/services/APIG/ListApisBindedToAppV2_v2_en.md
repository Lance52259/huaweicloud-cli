# ListApisBindedToAppV2

This API is used to query the APIs to which a specified app has been bound.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/app-auths/binded-apis`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --app_id
    required    string    query    App ID.
  --api_id
    optional    string    query    API ID.
  --api_name
    optional    string    query    API name.
  --env_id
    optional    string    query    ID of the environment in which the app has been authorized.
  --group_id
    optional    string    query    API group ID.
  --group_name
    optional    string    query    API group name.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --tags
    optional    string    query    API tag. Multiple API tags can be specified. The relationship between multiple parameter values is OR. If this parameter is not specified, no filtering tag is specified. If this parameter is set to #no_tags#, APIs without tags are filtered.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListApisBindedToAppV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListApisBindedToAppV2/v2 --skeleton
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
    "app_id": "value",
    "env_id": "value",
    "group_id": "value",
    "group_name": "value",
    "limit": 1,
    "offset": 1,
    "tags": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListApisBindedToAppV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  auths.[N]
    array<string>    API list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auths": [
    {
      "api_id": "5f918d104dc84480a75166ba99efff21",
      "api_name": "Api_http",
      "api_remark": "Web backend Api",
      "api_type": 1,
      "app_creator": "USER",
      "app_id": "356de8eb7a8742168586e5daf5339965",
      "app_name": "app_demo",
      "app_type": "apig",
      "auth_role": "PROVIDER",
      "auth_time": "2020-08-04T04:02:22Z",
      "auth_tunnel": "NORMAL",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE",
      "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
      "group_name": "api_group_001",
      "id": "dd29b33ae4394e3b924b582c6b40880b",
      "publish_id": "40e7162dc6b94bbbbb1a60d2a24b1b0c"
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
