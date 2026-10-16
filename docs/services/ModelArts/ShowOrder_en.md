# ShowOrder

This API is used to query order details.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/orders/{{order_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --order_name
    required    string    path    **Range**: N/A
```

## Examples

```bash
hcloud ModelArts ShowOrder --cli-profile=profileName --project_id=value --order_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    **Definition**: Number of resources associated with the order.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].resourceName
    string    **Definition**: Resource ID. The value is obtained from the **metadata.name** field in resource details.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].action
    string    **Definition**: Type of the resource change associated with the order.
    **Constraints**: N/A
    **Range**:
    - **createPool**: Create a resource pool.
    - **deletePool**: Delete a resource pool.
    - **createNode**: Create a node.
    - **deleteNode**: Delete a node. This option is mainly used for unsubscribing from yearly/monthly nodes.
    - **renew**: Renew a subscription.
    - **toPeriodic**: Change the billing mode to yearly/monthly.
    **Default Value**: N/A
  items.[N].status
    string    **Definition**: Change status of the resource associated with the order.
    **Constraints**: N/A
    **Range**:
    - **processing**: The resource is being processed.
    - **succeed**: The resource is processed.
    - **failed**: The resource fails to be processed.
    **Default Value**: N/A
  items.[N].beginTimestamp
    string    **Definition**: Timestamp when the resource starts to change, in milliseconds. For example, **1744285793000**.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].updateTimestamp
    string    **Definition**: Timestamp when the resource is last updated, in milliseconds. For example, **1744285793000**.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].message
    string    **Definition**: Execution information of resource change, for example, failure cause.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 4,
  "items": [
    {
      "action": "createPool",
      "begintimestamp": 1744285793000,
      "resourcename": "pool-9495-6f5da086876d4cd084d36f8bd3346036",
      "status": "succeed",
      "updatetimestamp": 1744286479000
    },
    {
      "action": "createNode",
      "begintimestamp": 1744286228000,
      "resourcename": "os-node-created-8jsnk",
      "status": "succeed",
      "updatetimestamp": 1744286479000
    },
    {
      "action": "createNode",
      "begintimestamp": 1744286228000,
      "resourcename": "os-node-created-lq4f8",
      "status": "succeed",
      "updatetimestamp": 1744286479000
    },
    {
      "action": "createNode",
      "begintimestamp": 1744286228000,
      "resourcename": "os-node-created-ggthb",
      "status": "succeed",
      "updatetimestamp": 1744286479000
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ModelArts.50015001",
  "error_msg": "Order {name} not found."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
