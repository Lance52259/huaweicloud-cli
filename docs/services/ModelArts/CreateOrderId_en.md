# CreateOrderId

This API is used to create a resource pool order ID. It is used when you need to apply for a new resource pool due to service expansion, resource insufficiency, or temporary resource requirements. You can use this API to change the pay-per-use billing mode to yearly/monthly. Before using this API, ensure that you have the permission to apply for resources, and the submitted resource pool configuration parameters (such as the resource type, capacity, and period) must comply with the system verification rules. Currently, only pay-per-use orders can be changed to yearly/monthly orders. After an order is created, the system generates a unique order ID, triggers the subsequent resource allocation, and records operation logs. If you do not have the required permissions, configuration parameters are missing or encounter an error (for example, the capacity exceeds the quota), the order type is not supported, or the system resources are insufficient, an error code and message are returned. No order ID is generated and no resource is occupied.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/pools/{{name}}/orderid`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    path    **Definition**: Resource pool ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --actionType
    optional    string    query    **Definition**: Order operation type.
    **Constraints**: N/A
    **Range**:
    - **toPeriod**: Change the billing mode from pay-per-use to yearly/monthly (default).
    **Default Value**: N/A
  --workspaceId
    optional    string    query    **Definition**: Workspace ID. The default value is **0**.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --actionType
    optional    string    body    **Definition**: Order type.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

1. Run `hcloud ModelArts CreateOrderId --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateOrderId --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "actionType": "value"
  },
  "path": {
    "name": "value",
    "project_id": "value"
  },
  "query": {
    "actionType": "value",
    "workspaceId": "value"
  }
}
```

```bash
hcloud ModelArts CreateOrderId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**: Order ID.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "orderId": "0123456789"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request"
}
```
### Error response example (HTTP 409)

```json
{
  "error_code": "ModelArts.50015000",
  "error_msg": "Pool already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
