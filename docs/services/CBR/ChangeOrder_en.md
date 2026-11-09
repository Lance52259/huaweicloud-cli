# ChangeOrder

This API is used to update the order information of a yearly/monthly product and return the information about the order to be paid.
> This API is in the OBT phase and cannot be used in some regions.

- Service: CBR (CBR)
- API Version: v1
- Request: `POST /v3/{{project_id}}/orders/change`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --product_info.product_id
    required    string    body    Product ID, which is obtained through the price query API. The value consists of 1 to 64 characters and can contain only letters, digits, underscores (_), and hyphens (-).
  --product_info.resource_size
    required    integer    body    Resource capacity. Value range: 10-10485760
  --product_info.resource_spec_code
    required    string    body    **Definition** 
    Resource specification code of the purchased cloud service product. 
    **Constraints** 
    N/A 
    **Range** 
    vault.backup.server.normal: server backup vault 
    vault.backup.turbo.normal: SFS Turbo backup vault 
    vault.backup.database.normal: database backup vault 
    vault.backup.volume.normal: disk backup vault 
    vault.backup.rds.normal: RDS backup vault 
    vault.replication.server.normal: server replication vault 
    vault.hybrid.server.normal: hybrid cloud server backup vault 
    **Default Value** 
    N/A
  --resource_id
    required    string    body    ID of the resource to be changed.
  --cloud_service_console_url
    optional    string    body    URL of the cloud service console. After the subscription is completed, this URL can be used to switch to the cloud service console page to view the information.
  --is_auto_pay
    optional    boolean    body    Whether to enable automatic payment. The default value is **false**.
  --product_info.resource_size_measure_id
    optional    integer    body    Resource capacity measurement ID. An enumerated value is as follows: 17: GB
  --promotion_info
    optional    string    body    Purchase discount.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBR ChangeOrder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBR ChangeOrder --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_service_console_url": "string",
    "is_auto_pay": true,
    "product_info": {
      "product_id": "string",
      "resource_size": 0,
      "resource_size_measure_id": 0,
      "resource_spec_code": "vault.backup.server.normal"
    },
    "promotion_info": "string",
    "resource_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBR ChangeOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  orderId
    string    Order ID
  retCode
    number    Change status code
  retMsg
    string    Change information
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "orderId": "CS2305291628MSG5A",
  "retCode": 0,
  "retMsg": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
