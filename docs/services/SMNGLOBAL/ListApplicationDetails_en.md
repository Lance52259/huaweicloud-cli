# ListApplicationDetails

This API is used to query details of an application.

- Service: SMNGLOBAL (SMNGLOBAL)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/applications/{{application_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --application_id
    required    string    path    Specifies the unique application ID.
  --domain_id
    required    string    path    Specifies the tenant's account ID.
```

## Examples

```bash
hcloud SMNGLOBAL ListApplicationDetails --cli-profile=profileName --application_id=value --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  name
    string    Specifies the application name.
  application_id
    string    Specifies the unique application ID.
  create_time
    string    Specifies the creation time. The UTC time is in **YYYY-MM-DDTHH:MM:SSZ** format.
  update_time
    string    Specifies the update time. The UTC time is in **YYYY-MM-DDTHH:MM:SSZ** format.
  remark
    string    Specifies the application remarks.
  package_name
    string    Name of the package created by the terminal app.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application_id": "9842de6e3c1d46018f0919b5fe6bb509",
  "create_time": "2023-07-16T16:16:44Z",
  "name": "smn_app_test",
  "package_name": "com.smn.test",
  "remark": "string",
  "request_id": "aaa2743a8d5541cda573e41b78f3e354",
  "update_time": "2023-07-16T16:16:44Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```

## Common Error Codes

No built-in error code data for this service.
