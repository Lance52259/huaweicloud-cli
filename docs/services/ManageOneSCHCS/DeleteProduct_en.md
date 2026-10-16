# DeleteProduct

Only operation administrators and VDC administrators can delete the products created by themselves. Deleted products cannot be queried.
1. The services in the draft or unpublished state can only be deleted. Those in the draft state can only be deleted only by their creators.
2. The product field is default=true (i.e., the default product), which can only be deleted by the machine account permission;
3. If a product has an incomplete order or an applied resource instance, the product cannot be deleted.
4. When Cloud Federation with Huawei Cloud and Cloud Federation with HCS services and other services are deleted, their endpoints will be deleted too.
5. When a service is deleted, the corresponding service on the portal and configured parameters to be set during approvals will also be deleted. If an operation administrator deletes a service, the record for taking the service offline will also be deleted.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `DELETE /rest/product/v3.0/products/{{product_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates the language used when the operation is performed. The value can be zh-cn (Chinese) or en-us (English).
  --product_id
    required    string    path    Indicates the product ID.
```

## Examples

```bash
hcloud ManageOneSCHCS DeleteProduct --cli-profile=profileName --product_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": true
}
```

## Common Error Codes

No built-in error code data for this service.
