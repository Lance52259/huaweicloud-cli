# ListPlatformDetails

This API is used to query details of a platform.

- Service: SMNGLOBAL (SMNGLOBAL)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/applications/{{application_id}}/platforms/{{platform_name}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --application_id
    required    string    path    Specifies the unique application ID.
  --domain_id
    required    string    path    Specifies the tenant's account ID.
  --platform_name
    required    string    path    Platform name. Currently, only **hms**, **oppo**, and **xiaomi** are supported.
```

## Examples

```bash
hcloud SMNGLOBAL ListPlatformDetails --cli-profile=profileName --application_id=value --domain_id=value --platform_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  hms.client_id
    string    Specifies the client ID of the HMS platform.
  hms.status
    integer    Specifies the platform verification status.
  hms.status_description
    string    Specifies the description of the platform verification status.
  oppo.app_key
    string    AppKey issued by OPPO PUSH to a valid app.
  oppo.status
    integer    Platform verification status.
  oppo.status_description
    string    Description of the platform verification status.
  xiaomi.status
    integer    Verification status of the Xiaomi platform. After the Xiaomi platform is created, the default verification status is successful.
  xiaomi.status_description
    string    Verification status description of the Xiaomi platform.
  request_id
    string    Unique request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "hms": {
    "client_id": 158567142,
    "status": 1,
    "status_description": "success"
  },
  "oppo": {
    "app_key": 158567142,
    "status": 1,
    "status_description": "success"
  },
  "request_id": "string",
  "xiaomi": {
    "status": 1,
    "status_description": "success"
  }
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
