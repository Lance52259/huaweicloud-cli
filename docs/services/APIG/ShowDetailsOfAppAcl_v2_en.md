# ShowDetailsOfAppAcl

This API is used to query the access control details about an app.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/apps/{{app_id}}/app-acl`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    required    string    path    App ID.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
```

## Examples

```bash
hcloud APIG ShowDetailsOfAppAcl/v2 --cli-profile=profileName --project_id=value --app_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  app_acl_type
    string    Type.
    - PERMIT (whitelist)
    - DENY (blacklist)
  app_acl_values.[N]
    array<string>    Access control values. The values can be IP addresses, IP address ranges, or CIDR blocks. Use hyphens (-) to separate IP address segments.
  app_id
    string    App ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_acl_type": "PERMIT",
  "app_acl_values": [
    "192.168.0.1",
    "192.168.0.5-192.168.0.10",
    "192.168.0.100/28"
  ],
  "app_id": "9ed8b7fe84224de681e7d7a5587e76dc"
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
