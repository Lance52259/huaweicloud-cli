# CreateEnvironmentVariableV2

After an API is published in different environments, the environment variables, such as the API service deployment address and request version number, may vary depending on the environment.

 Users can define different environment variables when defining APIs. When an API is called, ROMA Connect APIC replaces the variables with actual values to distinguish different environments.


 Environment variables are defined in an API group and can be used by all APIs in the group.

 1. The name of an environment variable must be unique. That is, an API group cannot have two variables with the same name in the same environment.
 2. Environment variables are case sensitive. That is, variables ABC and abc are different.
 3. After an environment variable is set, the debugging function of the API that uses the variable cannot be used.
 4. After the environment variables are defined, the places where the environment variables are used must be symmetric.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/env-variables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --variable_value
    required    string    body    The variable value can contain 1 to 255 characters, including letters, digits, underscores (_), hyphens (-), slashes (/), periods (.), and colons (:).
  --env_id
    optional    string    body    Environment ID.
  --group_id
    optional    string    body    API group ID.
  --variable_name
    optional    string    body    Variable name. The value is a string of 3 to 32 characters, which can contain letters, digits, underscores (_), and hyphens (-) and must start with a letter. In the API definition, the number sign (#) (case-sensitive) in the value of #Name is replaced with the variable value when the API is published in the environment.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateEnvironmentVariableV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateEnvironmentVariableV2 --skeleton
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
hcloud ROMA CreateEnvironmentVariableV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  variable_value
    string    The variable value can contain 1 to 255 characters, including letters, digits, underscores (_), hyphens (-), slashes (/), periods (.), and colons (:).
  env_id
    string    Environment ID.
  group_id
    string    API group ID.
  variable_name
    string    Variable name. The value is a string of 3 to 32 characters, which can contain letters, digits, underscores (_), and hyphens (-) and must start with a letter. In the API definition, the number sign (#) (case-sensitive) in the value of #Name is replaced with the variable value when the API is published in the environment.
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
