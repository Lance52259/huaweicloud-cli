# UpdateOrder

Used for updating yearly/monthly subscription order information

- Service: CBR (CBR)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/orders/{{order_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR UpdateOrder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR UpdateOrder --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloudServiceConsoleURL": "string",
    "productInfo": {
      "productId": "string",
      "resourceSize": 0,
      "resourceSizeMeasureId": 0,
      "resourceSpecCode": "string"
    },
    "promotion_info": "string",
    "resourceId": "string"
  },
  "path": {
    "order_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR UpdateOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
