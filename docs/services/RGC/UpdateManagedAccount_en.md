# UpdateManagedAccount

This API is used to update an organization account enrolled by RGC.

- Service: RGC (RGC)
- API Version: v1
- Request: `POST /v1/managed-organization/managed-accounts/{{managed_account_id}}/update`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RGC UpdateManagedAccount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RGC UpdateManagedAccount --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "blueprint": {
      "blueprint_product_id": "string",
      "blueprint_product_version": "string",
      "is_blueprint_has_multi_account_resource": true,
      "variables": "string"
    },
    "parent_organizational_unit_id": "string",
    "parent_organizational_unit_name": "string"
  },
  "path": {
    "managed_account_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RGC UpdateManagedAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  operation_id
    string    Operation ID for creating an account, enrolling an account, or registering an OU.
```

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
