# AttachPluginToApi

This API is used to bind an API with plug-ins.

- Plug-ins can be bound only to published APIs.

- Plug-ins take effect immediately after binding.

- Plug-ins take effect immediately after being modified.

- An API can be bound with only one plug-in of the same type. Binding another plug-in will overwrite the previous one.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis/{{api_id}}/plugins/attach`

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
    required    string    body    ID of the environment for binding to the API.
  --plugin_ids.[N]
    required    array<string>    body    IDs of bound plug-ins.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG AttachPluginToApi/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG AttachPluginToApi/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
    "plugin_ids": [
      {}
    ]
  },
  "path": {
    "api_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG AttachPluginToApi/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  attached_plugins.[N].api_id
    string    API ID.
  attached_plugins.[N].api_name
    string    API name.
  attached_plugins.[N].attached_time
    string    Binding time.
  attached_plugins.[N].env_id
    string    ID of the environment for binding to the API.
  attached_plugins.[N].env_name
    string    Name of the environment for binding to the API.
  attached_plugins.[N].plugin_attach_id
    string    Plug-in binding record ID.
  attached_plugins.[N].plugin_id
    string    Plug-in ID.
  attached_plugins.[N].plugin_name
    string    Plug-in name. Start with a letter, and include only letters, digits, hyphens (-), and underscores(_). (3 to 255 characters)
  attached_plugins.[N].plugin_scope
    string    Plug-in scope. global: Visible to all gateways.
  attached_plugins.[N].plugin_type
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
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "attached_plugins": [
    {
      "api_id": "8aa097b00e9843efabc9c593d11b769d",
      "api_name": "api_name",
      "attached_time": "2022-11-02T12:31:23.353Z",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE",
      "plugin_attach_id": "8aa097b00e9843efacb9c593d11b769e",
      "plugin_id": "5b729aa252764739b3s237ef0d66dc63",
      "plugin_name": "CORS",
      "plugin_scope": "global",
      "plugin_type": "cors"
    }
  ]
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
