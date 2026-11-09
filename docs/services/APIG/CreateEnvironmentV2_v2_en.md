# CreateEnvironmentV2

API providers can publish an API in different environments, such as the development, test, and production environments.


API information, such as the version, request address, and even request message, varies depending on the environment in which an API is published. For example, v1.0 of an API is published in the production environment, v1.1 in the test environment, and v1.2 in the development environment.


APIG provides environment management, enabling you to access APIG in different scenarios at minimal costs.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/envs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --name
    required    string    body    Environment name, which can contain letters, digits, and underscores (_) and must start with a letter.
  --remark
    optional    string    body    Description.
```

## Examples

```bash
hcloud APIG CreateEnvironmentV2/v2 --cli-profile=profileName --project_id=value --instance_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  create_time
    string    Creation time.
  id
    string    Environment ID.
  name
    string    Environment name.
  remark
    string    Description.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "create_time": "2020-07-31T06:41:43.511347628Z",
  "id": "7a1ad0c350844ee69479b47df9a881cb",
  "name": "DEV",
  "remark": "Development environment"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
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
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
