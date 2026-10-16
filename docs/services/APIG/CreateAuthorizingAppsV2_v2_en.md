# CreateAuthorizingAppsV2

An app cannot access any APIs after being created. To access an API in a specific environment, bind the app to the API in the environment.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/app-auths`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --api_ids.[N]
    required    array<string>    body    API list.[ You can specify both self-developed and purchased APIs.](tag:hws)
  --app_ids.[N]
    required    array<string>    body    App IDs.
  --env_id
    required    string    body    ID of the environment in which the apps will be authorized.
```

## Examples

1. Run `hcloud APIG CreateAuthorizingAppsV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG CreateAuthorizingAppsV2/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "api_ids": [
      {}
    ],
    "app_ids": [
      {}
    ],
    "env_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG CreateAuthorizingAppsV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "auths": [
    {
      "api_id": "5f918d104dc84480a75166ba99efff21",
      "app_id": "356de8eb7a8742168586e5daf5339965",
      "auth_result": {
        "status": "SUCCESS"
      },
      "auth_role": "PROVIDER",
      "auth_time": "22020-08-04T04:02:22.482227344Z",
      "auth_tunnel": "NORMAL",
      "id": "dd29b33ae4394e3b924b582c6b40880b"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:api_ids. Please refer to the support documentation"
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
  "error_code": "APIG.3004",
  "error_msg": "App 356de8eb7a8742168586e5daf5339965 does not exist"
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
