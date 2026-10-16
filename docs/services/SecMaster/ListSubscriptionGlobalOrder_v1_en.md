# ListSubscriptionGlobalOrder

This API is used to query the list of purchased resources.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/subscriptions/orders`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    required    string    header    Current environment language. **zh-cn**: simplified Chinese; **en-us**: English.
```

## Examples

```bash
hcloud SecMaster ListSubscriptionGlobalOrder/v1 --cli-profile=profileName --X-Language=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].project_id
    string    Project ID.
  resources.[N].region_id
    string    Code of the current region. The default value is null, indicating the current region.
  resources.[N].resources.[N].resource_id
    string    Resource ID.
  resources.[N].resources.[N].resource_size
    integer    Resource specifications.
  resources.[N].resources.[N].resource_type
    string    Resource type.
  resources.[N].resources.[N].resource_spec_code
    string    Resource specification code.
  resources.[N].resources.[N].create_time
    integer    Creation timestamp.
  resources.[N].resources.[N].expire_time
    integer    Expiration timestamp. This field is available only for pay-per-use resources.
  resources.[N].resources.[N].resource_status
    integer    Resource status. Currently, only resources that are running properly are returned, and the status value is 0.
  resources.[N].resources.[N].order_id
    string    Order ID. This field is available only for yearly/monthly resources.
  resources.[N].resources.[N].charging_mode
    string    Billing mode. Currently, the options are yearly/monthly (**PREPAID**) and pay-per-use (**POSTPAID**). The value is case-insensitive.
  resources.[N].resources.[N].to_period
    boolean    Whether the billing mode for the current resource can be changed from pay-per-use to yearly/monthly.
  resources.[N].resources.[N].tag_list.[N].key
    string    ID.
    Only letters, digits, underscores (_), and hyphens (-) are allowed. Length: [2, 36].
  resources.[N].resources.[N].tag_list.[N].value
    string    Content.
    Only letters, digits, underscores (_), and hyphens (-) are allowed. Length: [2, 36].
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "project_id": "15645222e8744afa985c93dab6341da6",
      "region_id": "demo-region",
      "resources": [
        {
          "charging_mode": "PREPAID",
          "create_time": 1765349400000,
          "expire_time": 1796885400000,
          "order_id": "CS2510212051NLDL4",
          "resource_id": "c9528aa2-d593-11f0-a34e-fa163e798915",
          "resource_size": 2,
          "resource_spec_code": "csb.professional",
          "resource_status": 0,
          "resource_type": "xxx.resource.type.secmaster.typical",
          "tag_list": [
            {
              "key": "dept",
              "value": "dev"
            }
          ],
          "to_period": false
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
