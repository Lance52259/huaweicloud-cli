# UpdatePlugin

This API is used to modify a plug-in.
- Plug-in names must be unique.
- The plug-in type and scope cannot be modified.

- Service: APIG (APIG)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/plugins/{{plugin_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --plugin_id
    required    string    path    Plug-in ID.
  --plugin_content
    required    string    body    Plug-in content in JSON format. For details, see the model definition.
    
    [CorsPluginContent](apig-api-CorsPluginContent.xml)
    [SetRespHeadersContent](apig-api-SetRespHeadersContent.xml)
    [KafkaLogContent](apig-api-KafkaLogContent.xml)
    [BreakerContent](apig-api-BreakerContent.xml)
    [RateLimitContent](apig-api-RateLimitContent.xml)
    [ThirdAuthContent](apig-api-ThirdAuthContent.xml)
    [ProxyCacheContent](apig-api-ProxyCacheContent.xml)
    [ProxyMirrorContent](apig-api-ProxyMirrorContent.xml)
    [OIDCAuthContent](apig-api-OIDCAuthContent.xml)
    [JWTAuthContent](apig-api-JWTAuthContent.xml)
  --plugin_name
    required    string    body    Plug-in name. Enter 3 to 255 characters, starting with a letter. Only letters, digits, and underscores (_) are allowed.
  --plugin_scope
    required    string    body    Plug-in scope. global: Visible to all gateways.
  --plugin_type
    required    string    body    Plug-in type.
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
  --remark
    optional    string    body    Plug-in description, with a maximum of 255 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG UpdatePlugin/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG UpdatePlugin/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "plugin_content": "value",
    "plugin_name": "value",
    "plugin_scope": "value",
    "plugin_type": "value",
    "remark": "value"
  },
  "path": {
    "instance_id": "value",
    "plugin_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG UpdatePlugin/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  create_time
    string    Creation time.
  plugin_content
    string    Plug-in content in JSON format. For details, see the model definition.
    
    [CorsPluginContent](apig-api-CorsPluginContent.xml)
    [SetRespHeadersContent](apig-api-SetRespHeadersContent.xml)
    [KafkaLogContent](apig-api-KafkaLogContent.xml)
    [BreakerContent](apig-api-BreakerContent.xml)
    [RateLimitContent](apig-api-RateLimitContent.xml)
    [ThirdAuthContent](apig-api-ThirdAuthContent.xml)
    [ProxyCacheContent](apig-api-ProxyCacheContent.xml)
    [ProxyMirrorContent](apig-api-ProxyMirrorContent.xml)
    [OIDCAuthResp](apig-api-OIDCAuthContent.xml)
    [JWTAuthContent](apig-api-JWTAuthContent.xml)
  plugin_id
    string    Plug-in ID.
  plugin_name
    string    Plug-in name. Start with a letter, and include only letters, digits, hyphens (-), and underscores(_). (3 to 255 characters)
  plugin_scope
    string    Plug-in scope. global: Visible to all gateways.
  plugin_type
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
  remark
    string    Plug-in description, with a maximum of 255 characters.
  update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2022-11-02T12:31:23.353Z",
  "plugin_content": "'{\n  \"allow_origin\": \"*\",\n  \"allow_methods\": \"GET,POST,PUT\",\n  \"allow_headers\": \"Content-Type,Accept,Accept-Ranges,Cache-Control\",\n  \"expose_headers\": \"X-Request-Id,X-Apig-Latency\",\n  \"max_age\": 172800,\n  \"allow_credentials\": true\n  }'",
  "plugin_id": "5b729aa252764739b3s237ef0d66dc63",
  "plugin_name": "CORS",
  "plugin_scope": "global",
  "plugin_type": "cors",
  "remark": "Cross-origin resource sharing",
  "update_time": "2022-11-02T12:31:23.353Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.3326",
  "error_msg": "The plugin name already exists"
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
  "error_code": "APIG.3068",
  "error_msg": "Plugin b294018ee0554156a875b3513e02e5b9 does not exist"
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
