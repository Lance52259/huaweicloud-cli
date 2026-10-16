# UpdateOrder

Used for updating yearly/monthly subscription order information

- Service: CBR (CBR)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/orders/{{order_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --order_id
    required    string    path    Order ID
  --productInfo.productId
    required    string    body    Product ID, which is obtained by calling the API for price inquiry. The value consists of 1 to 64 characters and can contain only letters, digits, underscores (_), and hyphens (-)..
  --productInfo.resourceSize
    required    integer    body    Specifies the resource size. The value ranges from 10 to 10,485,760.
  --productInfo.resourceSpecCode
    required    string    body    Resource specifications of the subscribed cloud service product.
     Enumeration values: [vault.backup.server.normal，vault.backup.turbo.normal, vault.backup.database.normal，vault.backup.volume.normal，vault.backup.rds.normal，vault.replication.server.normal，vault.hybrid.server.normal]
  --resourceId
    required    string    body    ID of the resource to be changed
  --cloudServiceConsoleURL
    optional    string    body    URL of the cloud service console. After the subscription is completed, this URL can be used to switch to the cloud service console page to view the information.
  --productInfo.resourceSizeMeasureId
    optional    integer    body    Resource capacity measurement ID. An enumerated value is as follows: **17: GB**
  --promotion_info
    optional    string    body    Promotion information
```

## Examples

1. Run `hcloud CBR UpdateOrder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR UpdateOrder --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cloudServiceConsoleURL": "value",
    "productInfo": {
      "productId": "value",
      "resourceSize": 1,
      "resourceSizeMeasureId": 1,
      "resourceSpecCode": "value"
    },
    "promotion_info": "value",
    "resourceId": "value"
  },
  "path": {
    "order_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CBR UpdateOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  orderId
    string    Order ID
  retCode
    string    Change status code
  retMsg
    string    Change information
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "orderId": "CS2305291628MSG5A",
  "retCode": "0",
  "retMsg": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
