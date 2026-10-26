# CreatePeriodElasticResourcePoolSpecChangeOrder

Interface for Placing an Order for Changing the Specifications of a Yearly/Monthly Elastic Resource Pool

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v3/{{project_id}}/orders/elastic-resource-pools/specification-change`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --elastic_resource_pool_name
    required    string    body    Specifies the name of the elastic resource pool. The name can contain only digits, lowercase letters, and underscores (_), but cannot start with an underscore or contain only digits. The value is a string of 1 to 128 characters.
  --target_cu
    required    integer    body    Target CU Size of Yearly/Monthly Packages
```

## Examples

```bash
hcloud DLI CreatePeriodElasticResourcePoolSpecChangeOrder --cli-profile=profileName --project_id=value --elastic_resource_pool_name=value --target_cu=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    -
  message
    string    -
  order_id
    string    Order ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "string",
  "order_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
