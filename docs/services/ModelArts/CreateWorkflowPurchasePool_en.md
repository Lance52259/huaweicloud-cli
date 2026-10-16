# CreateWorkflowPurchasePool

This API is used to buy a resource package for a billing workflow.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/workflows/{{workflow_id}}/service/packages`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_id
    required    string    path    Workflow ID.
  --order.sku_count
    required    string    body    Number of subscriptions.
  --pool_id
    required    string    body    Resource pool ID.
  --consume_limit
    optional    integer    body    Consumption limit.
  --created_at
    optional    string    body    Creation time.
  --current_consume
    optional    integer    body    Current consumption.
  --current_date
    optional    string    body    Current time.
  --limit_enable
    optional    boolean    body    Limit enabled.
  --order.id
    optional    string    body    Subscription ID.
  --order.sku.code
    optional    string    body    Billing code.
  --order.sku.period
    optional    string    body    Billing period.
  --order.sku.price
    optional    number    body    Price.
  --order.sku.queries_limit
    optional    integer    body    Number of queries.
  --package_id
    optional    string    body    Subscription package UUID. It is automatically generated when a subscription package is created.
  --service_id
    optional    string    body    Real-time service ID.
  --status
    optional    string    body    Service package status.
  --workflow_id
    optional    string    body    Workflow ID.
```

## Examples

1. Run `hcloud ModelArts CreateWorkflowPurchasePool --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateWorkflowPurchasePool --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "consume_limit": 1,
    "created_at": "value",
    "current_consume": 1,
    "current_date": "value",
    "limit_enable": true,
    "order": {
      "id": "value",
      "sku": {
        "code": "value",
        "period": "value",
        "price": 1,
        "queries_limit": 1
      },
      "sku_count": "value"
    },
    "package_id": "value",
    "pool_id": "value",
    "service_id": "value",
    "status": "value",
    "workflow_id": "value"
  },
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  }
}
```

```bash
hcloud ModelArts CreateWorkflowPurchasePool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  status
    string    Service package status.
  pool_id
    string    Resource pool ID.
  service_id
    string    Real-time service ID.
  workflow_id
    string    Workflow ID.
  order.id
    string    Subscription ID.
  order.sku.code
    string    Billing code.
  order.sku.period
    string    Billing period.
  order.sku.queries_limit
    integer    Number of queries.
  order.sku.price
    number    Price.
  order.sku_count
    string    Number of subscriptions.
  consume_limit
    integer    Consumption limit.
  current_consume
    integer    Current consumption.
  current_date
    string    Current time.
  limit_enable
    boolean    Limit enabled.
  created_at
    string    Creation time.
  package_id
    string    Subscription package UUID. It is automatically generated when a subscription package is created.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "consume_limit": 1000,
  "created_at": "2022-10-31T21:49:08.9729616+08:00",
  "order": {
    "id": "CS2210201956MBE5Z",
    "sku": {
      "code": "modelarts.dplan.workflow",
      "period": "day",
      "price": 4,
      "queries_limit": 1000
    },
    "sku_count": 1
  },
  "package_id": "33820375-d1bf-4751-93fe-9d0ee7b6829e",
  "pool_id": "pool-9ad2-04f258c84780d5a52f3bc00dc15aa5e7",
  "service_id": "f4e78e17-5af4-4b65-b677-382d0d2e1b84",
  "status": "available",
  "workflow_id": "b0f91eb4-431e-4acd-8d70-ef081435a6d0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
