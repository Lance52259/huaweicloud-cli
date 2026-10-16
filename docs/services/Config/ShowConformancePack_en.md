# ShowConformancePack

This API is used to query an assignment package by ID.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/conformance-packs/{{conformance_pack_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --conformance_pack_id
    required    string    path    Specifies the ID of an assignment package.
  --domain_id
    required    string    path    Specifies the domain ID.
```

## Examples

```bash
hcloud Config ShowConformancePack --cli-profile=profileName --conformance_pack_id=value --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2023-02-28T09:39:19Z",
  "deployment_id": "deployment_id_1234",
  "error_message": "policy assignments exceed quota",
  "id": "a0123456789",
  "name": "conformance_pack_name-e35r",
  "stack_id": "stack-id-1234",
  "stack_name": "stack-name-1234",
  "status": "CREATE_FAILED",
  "updated_at": "2023-02-28T09:39:19Z",
  "vars_structure": [
    {
      "var_key": "test",
      "var_value": "test"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
