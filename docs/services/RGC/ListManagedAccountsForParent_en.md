# ListManagedAccountsForParent

This API is used to list all enrolled accounts in a registered OU of an organization.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/managed-organization/managed-organizational-units/{{managed_organizational_unit_id}}/managed-accounts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --managed_organizational_unit_id
    required    string    path    ID of a registered OU.
  --limit
    optional    integer    query    Maximum number of pages that can be displayed on at once.
  --marker
    optional    string    query    Page marker.
```

## Examples

```bash
hcloud RGC ListManagedAccountsForParent --cli-profile=profileName --managed_organizational_unit_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "managed_accounts": [
    {
      "account_id": "string",
      "account_name": "string",
      "account_type": "string",
      "blueprint_product_id": "string",
      "blueprint_product_version": "string",
      "blueprint_status": "string",
      "created_at": "2023-11-15T07:35:06.683Z",
      "identity_store_user_name": "string",
      "is_blueprint_has_multi_account_resource": "boolean",
      "landing_zone_version": "string",
      "manage_account_id": "string",
      "message": "string",
      "owner": "string",
      "parent_organizational_unit_id": "string",
      "parent_organizational_unit_name": "string",
      "regions": [
        {
          "region": "string",
          "region_status": "string"
        }
      ],
      "state": "string",
      "updated_at": "2023-11-15T07:35:06.683Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "string"
  }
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
