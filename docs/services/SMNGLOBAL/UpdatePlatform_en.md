# UpdatePlatform

This API is used to update platform information.

- Service: SMNGLOBAL (SMNGLOBAL)
- API Version: v2
- Request: `PUT /v2/{{domain_id}}/applications/{{application_id}}/platforms/{{platform_name}}`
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
  --hms.client_id
    optional    string    body    Specifies the field used to authenticate the HMS platform. Use the value of **Client ID** in the OAuth 2.0 client ID parameter on the HMS platform.
  --hms.client_secret
    optional    string    body    Specifies the field used to authenticate the HMS platform. Use the value of **Client Secret** in the OAuth 2.0 client ID parameter on the HMS platform.
  --oppo.app_key
    optional    string    body    Field used to authenticate the OPPO platform. **AppKey** sent by the OPPO PUSH to a valid application.
  --oppo.master_secret
    optional    string    body    Field used to authenticate the OPPO platform. Server key delivered by OPPO PUSH during app registration. The value corresponds to that of **AppKey**.
  --xiaomi.app_secret
    optional    string    body    Field used to authenticate the Xiaomi platform. This field can be obtained from the developer website.
```

## Examples

1. Run `hcloud SMNGLOBAL UpdatePlatform --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMNGLOBAL UpdatePlatform --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "hms": {
      "client_id": "value",
      "client_secret": "value"
    },
    "oppo": {
      "app_key": "value",
      "master_secret": "value"
    },
    "xiaomi": {
      "app_secret": "value"
    }
  },
  "path": {
    "application_id": "value",
    "domain_id": "value",
    "platform_name": "value"
  }
}
```

```bash
hcloud SMNGLOBAL UpdatePlatform --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "02e0952a37c44cbf9ce7db43d22f0ac8"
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
