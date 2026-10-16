# CreateChangeOrder

Changes specifications, expands disk capacity.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/periodic/{{desktop_id}}/change/order`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_id
    required    string    path    Desktop ID.
  --type
    required    string    body    Type. The options can be **resizeDesktops** (changing specifications), **expandVolumes** (expanding a disk), and **meteredToPeriod** (changing pay-per-use to yearly/monthly).
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
  --exclusive_lites_product_id
    optional    string    body    Product ID of a desktop running on an exclusive host. This parameter is mandatory when **jobType** is set to **resizeExclusiveLites**.
  --expand_new_size
    optional    integer    body    Total size of the EVS disk after capacity expansion. This parameter is mandatory when **type** is set to **expandVolumes**. The value ranges from 10 to 32,760 and must be a multiple of 10.
  --expand_volume_id
    optional    string    body    ID of the EVS disk to be expanded. This parameter is mandatory when **type** is set to **expandVolumes**.
  --extend_param.is_auto_pay
    optional    string    body    Whether to automatically pay. **true**: yes; **false** (default value): no
  --is_auto_renew
    optional    integer    body    Whether to enable auto-renewal.
    * Auto-renewal is supported when the billing mode is changed from pay-per-use to yearly/monthly.
    * **0**: disabled; **1**: enabled
    * The default value is **0**, indicating that auto-renewal is disabled.
  --new_quantity
    optional    integer    body    Total number of desktops running on an exclusive host after the number of desktops is changed. This parameter is mandatory when **jobType** is set to **resizeExclusiveLites**.
  --period_num
    optional    integer    body    Number of subscription terms. This parameter is mandatory when **type** is set to **meteredToPeriod** and **is_subscribe** is set to **true**.
  --period_type
    optional    integer    body    Subscription term. **2** indicates monthly and **3** indicates yearly. This parameter is mandatory when **type** is set to **meteredToPeriod** and **is_subscribe** is set to **true**.
  --resize_product_id
    optional    string    body    ID of the product after the change. This parameter is mandatory when **type** is set to **resizeDesktops**.
```

## Examples

1. Run `hcloud Workspace CreateChangeOrder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateChangeOrder --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "enterprise_project_id": "value",
    "exclusive_lites_product_id": "value",
    "expand_new_size": 1,
    "expand_volume_id": "value",
    "extend_param": {
      "is_auto_pay": "value"
    },
    "is_auto_renew": 1,
    "new_quantity": 1,
    "period_num": 1,
    "period_type": 1,
    "resize_product_id": "value",
    "type": "value"
  },
  "path": {
    "desktop_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CreateChangeOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  order_id
    string    Order ID, which is returned when an order is successfully placed.
  job_id
    string    Task ID, which is returned when an order is successfully placed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "order_id": "CS2108102036B2CAI"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
