# UpdateManagedAccount

This API is used to update an organization account enrolled by RGC.

- Service: RGC (RGC)
- API Version: v1
- Request: `POST /v1/managed-organization/managed-accounts/{{managed_account_id}}/update`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --managed_account_id
    required    string    path    ID of an enrolled account.
  --parent_organizational_unit_id
    required    string    body    ID of a registered parent OU.
  --parent_organizational_unit_name
    required    string    body    Name of a registered parent OU.
  --blueprint.blueprint_product_id
    optional    string    body    Template ID.
  --blueprint.blueprint_product_version
    optional    string    body    Template version.
  --blueprint.is_blueprint_has_multi_account_resource
    optional    boolean    body    Whether the template contains multi-account resources.
  --blueprint.variables
    optional    string    body    Parameters for template deployment.
```

## Examples

1. Run `hcloud RGC UpdateManagedAccount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RGC UpdateManagedAccount --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "blueprint": {
      "blueprint_product_id": "value",
      "blueprint_product_version": "value",
      "is_blueprint_has_multi_account_resource": true,
      "variables": "value"
    },
    "parent_organizational_unit_id": "value",
    "parent_organizational_unit_name": "value"
  },
  "path": {
    "managed_account_id": "value"
  }
}
```

```bash
hcloud RGC UpdateManagedAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operation_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
