# ShowDetailsOfAppCodeV2

This API is used to query the details of an AppCode created for an app for simple authentication.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/apps/{{app_id}}/app-codes/{{app_code_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_code_id
    required    string    path    AppCode ID.
  --app_id
    required    string    path    App ID.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
```

## Examples

```bash
hcloud APIG ShowDetailsOfAppCodeV2/v2 --cli-profile=profileName --project_id=value --app_code_id=value --app_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  app_code
    string    AppCode value.
    
    
    
    It can contain 64 to 180 characters, starting with a letter, digit, plus sign (+), or slash (/). Only letters, digits, and the following special characters are allowed: +_!@#$%-/=
  app_id
    string    App ID.
  create_time
    string    Creation time.
  id
    string    ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "app_code": "fdc8d90a30174460a91ddacfa54d6f04c92e523a85cc4a1894f87cb13b6f572a",
  "app_id": "9ed8b7fe84224de681e7d7a5587e76dc",
  "create_time": "2020-07-24T02:31:45Z",
  "id": "b3d34f746d0847fb95138670e10207ed"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:app_id. Please refer to the support documentation"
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
  "error_msg": "App 9ed8b7fe84224de681e7d7a5587e76dc does not exist"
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
