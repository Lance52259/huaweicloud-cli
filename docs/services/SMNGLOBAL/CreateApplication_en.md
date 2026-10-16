# CreateApplication

This API is used to create an application. A tenant can create a maximum of 100 applications.

- Service: SMNGLOBAL (SMNGLOBAL)
- API Version: v2
- Request: `POST /v2/{{domain_id}}/applications`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Specifies the tenant's account ID.
  --name
    required    string    body    Specifies the application name.
  --package_name
    required    string    body    Package name of the application.
  --remark
    optional    string    body    Specifies the application remarks.
```

## Examples

1. Run `hcloud SMNGLOBAL CreateApplication --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMNGLOBAL CreateApplication --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "name": "value",
    "package_name": "value",
    "remark": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud SMNGLOBAL CreateApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  application_id
    string    Specifies the unique application ID.
  request_id
    string    Specifies the unique request ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "application_id": "9842de6e3c1d46018f0919b5fe6bb509",
  "request_id": "5e16de057e994fbebaf65e0622ffca0b"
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
