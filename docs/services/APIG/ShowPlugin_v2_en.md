# ShowPlugin

This API is used to query the details of a plug-in.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/plugins/{{plugin_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --plugin_id
    required    string    path    Plug-in ID.
```

## Examples

```bash
hcloud APIG ShowPlugin/v2 --cli-profile=profileName --project_id=value --instance_id=value --plugin_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2022-11-02T12:31:23.353Z",
  "plugin_content": "{\"allow_origin\": \"*\",\"allow_methods\": \"GET,POST,PUT\",\"allow_headers\": \"Content-Type,Accept,Accept-Ranges,Cache-Control\",\"expose_headers\": \"X-Request-Id,X-Apig-Latency\",\"max_age\": 172800,\"allow_credentials\": true}",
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
