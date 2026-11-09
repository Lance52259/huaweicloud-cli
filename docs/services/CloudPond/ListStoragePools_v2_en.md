# ListStoragePools

This API is used to list storage pools.

- Service: CloudPond (CloudPond)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/storage-pools`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
  --edge_site_id
    optional    string    query    Edge site ID
  --limit
    optional    integer    query    Page size
  --marker
    optional    string    query    Pagination identifier
  --status
    optional    array    query    Storage pools queried by status. Multiple values are supported for query.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudPond ListStoragePools/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudPond ListStoragePools/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "edge_site_id": "value",
    "limit": 1,
    "marker": "value",
    "status": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudPond ListStoragePools/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  storage_pools.[N].id
    string    Storage Pool ID
  storage_pools.[N].name
    string    Storage Pool Name
  storage_pools.[N].edge_site_id
    string    Edge site ID
  storage_pools.[N].storage_type
    string    Storage type
  storage_pools.[N].status
    string    Storage pool statuses:
    - **CREATING**: creating
    - **AVAILABLE**: available
    - **EXPANDING**: being expanded
    - **PENDING_PAYMENT**: Pending payment
    - **FROZEN**: frozen
  storage_pools.[N].assigned_size
    integer    Storage pool size.
    The size is the storage capacity that has been purchased.
  storage_pools.[N].product_info.cloud_service_type
    string    Cloud service type.
  storage_pools.[N].product_info.resource_type
    string    Resource type.
  storage_pools.[N].product_info.resource_spec_code
    string    Resource code.
  storage_pools.[N].capacity
    integer    Total capacity.
  storage_pools.[N].market_options.charge_mode
    string    Billing mode.
    - **prepaid**: yearly/monthly
  storage_pools.[N].market_options.prepaid_options.order_id
    string    Order ID
  storage_pools.[N].market_options.prepaid_options.product_id
    string    Product ID
  storage_pools.[N].market_options.prepaid_options.pay_mode
    string    Yearly/Monthly payment.
    - **FULL**: full upfront
    - **HALF**: half upfront
    - **PAID_BY_YEAR**: Yearly
    - **ZERO_PAID_BY_YEAR**: zero upfront, yearly
  storage_pools.[N].market_options.strategies.[N].status
    string    O&M status:
    - **FREEZE**: frozen
  storage_pools.[N].market_options.strategies.[N].scene
    string    Resource operations status:
    **ARREAR**: The account is in arrears.
    **POLICE**: public security.
    **ILLEGAL**: violation scenario.
    **VERIFY**: The resource is frozen because the user fails to pass the real-name authentication.
  storage_pools.[N].market_options.strategies.[N].effect
    string    Resource operations:
    **DELETABLE**: deletable
    **UNDELETABLE**: unable to delete
  storage_pools.[N].created_at
    string    Creation time.
  storage_pools.[N].updated_at
    string    Update time.
  storage_pools.[N].parent_id
    string    ID of the storage pool associated with the pre-generated storage pool in the capacity expansion scenario.
  page_info.next_marker
    string    Next page marker
  page_info.current_count
    integer    Number of records on the current page
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1
  },
  "storage_pools": [
    {
      "assigned_size": 36,
      "capacity": 144,
      "edge_site_id": "a4a36874-c41b-4295-9fd5-6823864fd564",
      "id": "d70a8f73-edef-4b71-beb3-7dbc22f0365e",
      "market_options": {
        "charge_mode": "prepaid",
        "prepaid_options": {
          "order_id": "CS2201181056V3SK6",
          "pay_mode": "FULL",
          "product_id": "OFFI644832402269233154"
        }
      },
      "name": "SAS-ojoiv",
      "product_info": {
        "cloud_service_type": "hws.service.type.ies",
        "resource_spec_code": "ies.blockstorage.gear1",
        "resource_type": "hws.resource.type.iesvolume"
      },
      "status": "AVAILABLE",
      "storage_type": "SAS"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
