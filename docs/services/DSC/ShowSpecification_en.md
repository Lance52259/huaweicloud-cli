# ShowSpecification

This API is used to query resource provisioning information and query order details based on the project ID.

- Service: DSC (DSC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/period/product/specification`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DSC ShowSpecification --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  orderInfos.[N].tenantId
    string    Tenant ID
  orderInfos.[N].periodType
    string    Subscription period type
  orderInfos.[N].periodNum
    integer    Subscription periods
  orderInfos.[N].resourceId
    string    Resource ID
  orderInfos.[N].productInfo.allResourceNames.[N]
    array<string>    Resource list
  orderInfos.[N].productInfo.cloudServiceType
    string    Cloud service type
  orderInfos.[N].productInfo.displayId
    string    Display ID
  orderInfos.[N].productInfo.productId
    string    Product ID
  orderInfos.[N].productInfo.productSpecDesc
    string    Product specification description
  orderInfos.[N].productInfo.resourceName
    string    Resource name
  orderInfos.[N].productInfo.resourceSize
    integer    Number of databases supported by the product or the number of OBS scans supported by the product
  orderInfos.[N].productInfo.resourceSizeMeasureId
    integer    Resource capacity measurement ID. The example values are as follows: 15: mbps (used when bandwidth is purchased), 17: gb (used when EVS disks are purchased), 14: number/time.
  orderInfos.[N].productInfo.resourceSpecCode
    string    Product code
  orderInfos.[N].productInfo.resourceType
    string    Resource type
  orderInfos.[N].productInfo.usageFactor
    string    Coefficient in use
  orderInfos.[N].productInfo.usageMeasureId
    integer    Capacity measurement ID in use
  orderInfos.[N].productInfo.usageValue
    number    Value in use
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "orderInfos": [
    {
      "periodNum": 1,
      "periodType": 2,
      "productInfo": {
        "cloudServiceType": "hws.service.type.sdg",
        "productId": "xxxxxxxxxxxx",
        "resourceSize": 30,
        "resourceSizeMeasureId": 30,
        "resourceSpecCode": "base_professional",
        "resourceType": "hws.resource.type.dsc.base"
      },
      "resourceId": "xxxxxxxxxxxx",
      "tenantId": "xxxxxxxxxxxx"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
