# UpdateEnvironmentV2

This API is used to modify the information about an environment. Only the name and remark attributes of an environment can be modified.

- Service: APIG (APIG)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/envs/{{env_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --env_id
    required    string    path    Environment ID.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --name
    required    string    body    Environment name, which can contain letters, digits, and underscores (_) and must start with a letter.
  --remark
    optional    string    body    Description.
```

## Examples

1. Run `hcloud APIG UpdateEnvironmentV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG UpdateEnvironmentV2/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "name": "value",
    "remark": "value"
  },
  "path": {
    "env_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG UpdateEnvironmentV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2020-07-31T06:41:43Z",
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
