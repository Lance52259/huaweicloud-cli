# ShowDetailsOfAppConfigV2

Querying Details of an Application Configuration

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/apps/{{app_id}}/configs/{{app_config_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_config_id
    required    string    path    Application configuration ID.
  --app_id
    required    string    path    Application ID
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud ROMA ShowDetailsOfAppConfigV2 --cli-profile=profileName --project_id=value --app_config_id=value --app_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  app_id
    string    Application ID
  config_name
    string    Application configuration name.
  config_type
    string    Application configuration type.
  config_value
    string    Application configuration value.
  description
    string    Description of an application configuration.
  id
    string    Application configuration ID.
  update_time
    string    Time when the application configuration was updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_id": "98df09fb-d459-4cbf-83a7-2b55ca6f3d5d",
  "config_name": "app-config-demo",
  "config_type": 1,
  "config_value": "",
  "description": "",
  "id": "a8bf4963c54544be81d5af4cc4630bde",
  "update_time": "2020-09-07T07:05:41.96969041Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:config_name. Please refer to the support documentation"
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
  "error_code": "APIG.3081",
  "error_msg": "authorizer with id: 0d982c1ac3da493dae47627b6439fc5c not found"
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
