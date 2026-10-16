# ShowUserChargeType

This API is used to query the current tenant (billing) type.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/domain/charge-type`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CodeArtsBuild ShowUserChargeType --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.type
    string    Package type.
  result.charge_type
    string    Billing mode.
  result.main_resource_list.[N].status
    string    Status.
  result.main_resource_list.[N].service_type
    string    Service type.
  result.main_resource_list.[N].resource_type
    string    Resource type.
  result.main_resource_list.[N].resource_spec_code
    string    Resource package type.
  error
    string    Returned error message.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "charge_type": "effective_business_service",
    "main_resource_list": [
      {
        "resource_spec_code": "codearts.china.enterprise",
        "resource_type": "hws.resource.type.codearts.combo",
        "service_type": "hws.service.type.devcloud",
        "status": "normal"
      }
    ],
    "type": "charge_type"
  },
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
