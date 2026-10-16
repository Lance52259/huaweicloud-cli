# CreateAccount

This API is used to create an account in a registered OU of an organization.

- Service: RGC (RGC)
- API Version: v1
- Request: `POST /v1/managed-organization/managed-accounts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --account_name
    required    string    body    Name of an enrolled account.
  --parent_organizational_unit_id
    required    string    body    ID of a registered parent OU.
  --parent_organizational_unit_name
    required    string    body    Name of a registered parent OU.
  --account_email
    optional    string    body    Email address of an enrolled account.
  --blueprint.blueprint_product_id
    optional    string    body    Template ID.
  --blueprint.blueprint_product_version
    optional    string    body    Template version.
  --blueprint.is_blueprint_has_multi_account_resource
    optional    boolean    body    Whether the template contains multi-account resources.
  --blueprint.variables
    optional    string    body    Parameters for template deployment.
  --identity_store_email
    optional    string    body    Email address used for IAM Identity Center.
  --identity_store_user_name
    optional    string    body    Name of an IAM Identity Center user.
  --phone
    optional    string    body    Mobile number.
```

## Examples

1. Run `hcloud RGC CreateAccount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RGC CreateAccount --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "account_email": "value",
    "account_name": "value",
    "blueprint": {
      "blueprint_product_id": "value",
      "blueprint_product_version": "value",
      "is_blueprint_has_multi_account_resource": true,
      "variables": "value"
    },
    "identity_store_email": "value",
    "identity_store_user_name": "value",
    "parent_organizational_unit_id": "value",
    "parent_organizational_unit_name": "value",
    "phone": "value"
  }
}
```

```bash
hcloud RGC CreateAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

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
