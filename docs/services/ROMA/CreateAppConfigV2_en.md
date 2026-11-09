# CreateAppConfigV2

Creating an Application Configuration

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/apps/{{app_id}}/configs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    required    string    path    Application ID
  --instance_id
    required    string    path    Instance ID.
  --config_type
    required    string    body    Application configuration type.
     - variable: template variable
     - password: password
     - certificate: certificate
  --config_name
    optional    string    body    Application configuration name.
    
     The value can contain letters, digits, underscores (_), hyphens (-), periods (.), and at signs (@), and must start with a letter.
  --config_value
    optional    string    body    Application configuration value.
     - If config_type is set to variable, config_value is the value of the template variable.
     - If config_type is set to password, config_value indicates the password.
     - If config_type is set to certificate, config_value must contain public_key (mandatory), private_key (mandatory), and passphrase (optional), in the format of "{\\"public_key\\": \"\,\\"private_key\\":\\"\\",\\"passphrase\\":\\"\\"}".
  --description
    optional    string    body    Description of an application configuration.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateAppConfigV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateAppConfigV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "config_name": "string",
    "config_type": "variable",
    "config_value": "string",
    "description": "string"
  },
  "path": {
    "app_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA CreateAppConfigV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "app_id": "98df09fb-d459-4cbf-83a7-2b55ca6f3d5d",
  "config_name": "app-config-demo",
  "config_type": "variable",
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
  "error_code": "APIG.3019",
  "error_msg": "The app does not exist"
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
