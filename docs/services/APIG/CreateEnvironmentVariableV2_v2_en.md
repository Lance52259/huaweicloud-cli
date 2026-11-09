# CreateEnvironmentVariableV2

Publishing an API in different environments may involve various variables, such as API service deployment address and request version.


You can define environment variables when creating an API. When the API is called, the environment variables will be replaced with the variable values to distinguish environments.


Environment variables are defined for an API group and apply to all APIs in the group.

> 1. Environment variable names must be unique for an API group in the same environment.
> 2. Environment variable names are case-sensitive. For example, ABC and abc are two different variables.
> 3. APIs that use environment variables cannot be debugged.
> 4. You must enclose an environment variable in number signs (#) so that it can be replaced with the actual value of the environment in which the API is published. For example, if the URL of an API is https://#address#:8080 and the value of variable address is 192.168.1.5 in the RELEASE environment, the real URL of the API is https://192.168.1.5:8080 after publishing.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/env-variables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --variable_value
    required    string    body    The variable value can contain 1 to 255 characters. Only letters, digits, and special characters (_-/.:) are allowed.
  --env_id
    optional    string    body    Environment ID.
  --group_id
    optional    string    body    API group ID.
  --variable_name
    optional    string    body    Variable name, which can contain 3 to 32 characters, starting with a letter. Only letters, digits, hyphens (-), and underscores (_) are allowed. The variable name is equivalent to **#Name#** in an API definition. Characters between the number signs are case-sensitive. The variable name will be replaced with the variable value after API publication.
    
    > Chinese characters must be in UTF-8 or Unicode format.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG CreateEnvironmentVariableV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG CreateEnvironmentVariableV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "env_id": "7a1ad0c350844ee69479b47df9a881cb",
    "group_id": "73c58022f20d495aa18885d718647f09",
    "variable_name": "address",
    "variable_value": "192.168.1.5"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG CreateEnvironmentVariableV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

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
  "error_code": "APIG.3003",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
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
