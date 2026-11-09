# ListApiAttachedPlugins

This API is used to query the plug-ins bound to an API.
- Query plug-ins bound to a specified API
- Pagination query
- Fuzzy query by plug-in name

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis/{{api_id}}/attached-plugins`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --api_id
    required    string    path    API ID.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --env_id
    optional    string    query    Environment ID.
  --env_name
    optional    string    query    Environment name.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --plugin_id
    optional    string    query    Plug-in ID.
  --plugin_name
    optional    string    query    Plug-in name.
  --plugin_type
    optional    string    query    Plug-in type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListApiAttachedPlugins/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListApiAttachedPlugins/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "api_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "env_id": "value",
    "env_name": "value",
    "limit": 1,
    "offset": 1,
    "plugin_id": "value",
    "plugin_name": "value",
    "plugin_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListApiAttachedPlugins/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  plugins.[N].attached_time
    string    Binding time.
  plugins.[N].create_time
    string    Creation time.
  plugins.[N].env_id
    string    ID of the environment for binding to the API.
  plugins.[N].env_name
    string    Name of the environment for binding to the API.
  plugins.[N].plugin_attach_id
    string    Plug-in binding record ID.
  plugins.[N].plugin_content
    string    Plug-in content in JSON format.
  plugins.[N].plugin_id
    string    Plug-in ID.
  plugins.[N].plugin_name
    string    Plug-in name. Start with a letter, and include only letters, digits, hyphens (-), and underscores(_). (3 to 255 characters)
  plugins.[N].plugin_scope
    string    Plug-in scope. global: Visible to all gateways.
  plugins.[N].plugin_type
    string    Plug-in type.
    - **cors**: Cross-origin resource sharing.
    - **set_resp_headers**: HTTP response header management.
    - **kafka_log**: Kafka log push.
    - **breaker**: Circuit breaker.
    - **rate_limit**: Request throttling.
    - **third_auth**: Third-party authentication.
    - **proxy_cache**: Response cache.
    - **proxy_mirror**: Request mirroring.
    - **oidc_auth**: OIDC authentication.
    - **jwt_auth**: JWT authentication.
  plugins.[N].remark
    string    Plug-in description, with a maximum of 255 characters.
  plugins.[N].update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "plugins": [
    {
      "attached_time": "2022-11-02T12:31:23.353Z",
      "create_time": "2022-11-02T12:31:23.353Z",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE",
      "plugin_attach_id": "8aa097b00e9843efacb9c593d11b769e",
      "plugin_content": "{\"allow_origin\": \"*\",\"allow_methods\": \"GET,POST,PUT\",\"allow_headers\": \"Content-Type,Accept,Accept-Ranges,Cache-Control\",\"expose_headers\": \"X-Request-Id,X-Apig-Latency\",\"max_age\": 172800,\"allow_credentials\": true}",
      "plugin_id": "5b729aa252764739b3s237ef0d66dc63",
      "plugin_name": "CORS",
      "plugin_scope": "global",
      "plugin_type": "cors",
      "remark": "Cross-origin resource sharing",
      "update_time": "2022-11-02T12:31:23.353Z"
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
  "error_msg": "Invalid parameter value,parameterName:instance_id. Please refer to the support documentation"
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
