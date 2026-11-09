# ListManagedAccountsForParent

This API is used to list all enrolled accounts in a registered OU of an organization.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/managed-organization/managed-organizational-units/{{managed_organizational_unit_id}}/managed-accounts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output

Successful response (HTTP 200) fields:

```text
  managed_accounts.[N].landing_zone_version
    string    Landing zone version of an enrolled account.
  managed_accounts.[N].manage_account_id
    string    Management account ID.
  managed_accounts.[N].account_id
    string    ID of an enrolled account.
  managed_accounts.[N].account_name
    string    Name of an enrolled account.
  managed_accounts.[N].account_type
    string    Type of an enrolled account.
  managed_accounts.[N].owner
    string    Source where an enrolled account was created. It can be CUSTOM or RGC.
  managed_accounts.[N].state
    string    Status of an enrolled account.
  managed_accounts.[N].message
    string    Description of the error status.
  managed_accounts.[N].parent_organizational_unit_id
    string    ID of a registered parent OU.
  managed_accounts.[N].parent_organizational_unit_name
    string    Name of a registered parent OU.
  managed_accounts.[N].identity_store_user_name
    string    Name of an IAM Identity Center user.
  managed_accounts.[N].blueprint_product_id
    string    Template ID.
  managed_accounts.[N].blueprint_product_version
    string    Template version.
  managed_accounts.[N].blueprint_status
    string    Template deployment status. It can be failed, completed, or processing.
  managed_accounts.[N].is_blueprint_has_multi_account_resource
    boolean    Whether the template contains multi-account resources.
  managed_accounts.[N].regions.[N].region
    string    Region name.
  managed_accounts.[N].regions.[N].region_status
    string    Region status. It can be available or unavailable.
  managed_accounts.[N].created_at
    string    Time when an enrolled account was created.
  managed_accounts.[N].updated_at
    string    Time when an enrolled account was updated.
  page_info
    string    Number of records displayed on the current page.
  page_info.next_marker
    string    Used in the marker request parameter to get the next part of the output. Repeat this operation until the response element comes back as null. If present, more output is available than that included in the current response.
  page_info.current_count
    integer    Number of records displayed on the current page.
```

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
