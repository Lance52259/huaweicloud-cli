# UpdateEnvironmentVariableV2

This API is used to modify an environment variable. If an environment variable is referenced by the backend service address of an API, modifying the environment variable will publish all APIs that use the variable again.

- Service: APIG (APIG)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/env-variables/{{env_variable_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --env_variable_id
    required    string    path    Environment variable ID.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --variable_value
    required    string    body    The variable value can contain 1 to 255 characters. Only letters, digits, and special characters (_-/.:) are allowed.
```

## Examples

```bash
hcloud APIG UpdateEnvironmentVariableV2/v2 --cli-profile=profileName --project_id=value --env_variable_id=value --instance_id=value --variable_value=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  variable_value
    string    The variable value can contain 1 to 255 characters. Only letters, digits, and special characters (_-/.:) are allowed.
  env_id
    string    Environment ID.
  group_id
    string    API group ID.
  variable_name
    string    Variable name, which can contain 3 to 32 characters, starting with a letter. Only letters, digits, hyphens (-), and underscores (_) are allowed. The variable name is equivalent to **#Name#** in an API definition. Characters between the number signs are case-sensitive. The variable name will be replaced with the variable value after API publication.
    
    > Chinese characters must be in UTF-8 or Unicode format.
  id
    string    Environment variable ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "env_id": "7a1ad0c350844ee69479b47df9a881cb",
  "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
  "id": "25054838a624400bbf2267cf5b3a3f70",
  "variable_name": "address",
  "variable_value": "192.168.1.5"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:variable_name"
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
  "error_code": "APIG.3003",
  "error_msg": "Environment 7a1ad0c350844ee69479b47df9a881cb does not exist"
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
