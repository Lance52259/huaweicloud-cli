# ShowStoragePool

Viewing Storage Pool Details

- Service: CloudPond (CloudPond)
- API Version: v1
- Request: `GET /v1/{{domain_id}}/storage-pools/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
  --id
    required    string    path    Storage pool ID
```

## Examples

```bash
hcloud CloudPond ShowStoragePool/v1 --cli-profile=profileName --domain_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  storage_pool.id
    string    Storage pool ID
  storage_pool.name
    string    Storage pool name
  storage_pool.edge_site_id
    string    Edge site ID
  storage_pool.storage_type
    string    Storage type.
    - **SAS**: High I/O
    - **SSD**: Ultra-high I/O
    - **SAS_SD**: High I/O (software-defined)
    - **SSD_SD**: Ultra-high I/O (software-defined)
    - **SAS_ARM**: High I/O (Kunpeng)
    - **SSD_ARM**: Ultra-high I/O (Kunpeng)
    - **VS_SMALL_CAP**: Edge object storage (small-capacity)](tag:hws)
    - **VS_MEDIUM_CAP**: Edge object storage (medium-capacity)](tag:hws)
    - **VS_LARGE_CAP**: Edge object storage (large-capacity)](tag:hws)
    - **CBR_STANDARD_SMALL_CAP**: Cloud Backup and Recovery (basic edition) (small-capacity)
    - **CBR_STANDARD_MEDIUM_CAP**: Cloud Backup and Recovery (basic edition) (medium-capacity)
    - **CBR_STANDARD_LARGE_CAP**: Cloud Backup and Recovery (basic edition) (large-capacity)
    - **CBR_PROFESSIONAL_SMALL_CAP**: Cloud Backup and Recovery (professional edition) (small-capacity)
    - **CBR_PROFESSIONAL_MEDIUM_CAP**: Cloud Backup and Recovery (professional edition) (medium-capacity)
    - **CBR_PROFESSIONAL_LARGE_CAP**: Cloud Backup and Recovery (professional edition) (large-capacity)
  storage_pool.status
    string    Storage pool statuses:
    - **CREATING**: creating
    - **AVAILABLE**: available
    - **EXPANDING**: being expanded
    - **PENDING_PAYMENT**: Pending payment
    - **FROZEN**: frozen
  storage_pool.assigned_size
    integer    Storage pool size
    Purchased storage capacity
  storage_pool.resource_spec_code
    string    Resource specifications code
  storage_pool.product_info.cloud_service_type
    string    Cloud service type.
  storage_pool.product_info.resource_type
    string    Resource type.
  storage_pool.product_info.resource_spec_code
    string    Resource code
  storage_pool.capacity
    integer    Total capacity
  storage_pool.market_options.charge_mode
    string    Billing mode.
    - **prepaid**: yearly/monthly
  storage_pool.market_options.prepaid_options.order_id
    string    Order ID
  storage_pool.market_options.prepaid_options.product_id
    string    Product ID
  storage_pool.market_options.prepaid_options.pay_mode
    string    Yearly/Monthly payment.
    - **FULL**: full upfront
    - **HALF**: half upfront
    - **PAID_BY_YEAR**: Yearly
    - **ZERO_PAID_BY_YEAR**: zero upfront, yearly
  storage_pool.market_options.strategies.[N].status
    string    O&M status:
    - **FREEZE**: frozen
  storage_pool.market_options.strategies.[N].scene
    string    Resource operations status:
    - **ARREAR**: The account is in arrears.
    **POLICE**: public security.
    **ILLEGAL**: violation scenario.
    **VERIFY**: The resource is frozen because the user fails to pass the real-name authentication.
  storage_pool.market_options.strategies.[N].effect
    string    Resource operations:
    **DELETABLE**: deletable
    **UNDELETABLE**: unable to delete
  storage_pool.created_at
    string    Time when the storage pool was created
  storage_pool.updated_at
    string    Time when the storage pool was updated
  storage_pool.effected_at
    string    Time when the storage pool was effect
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "storage_pool": {
    "assigned_size": 36,
    "capacity": 144,
    "created_at": "2022-01-18T02:56:02.76091Z",
    "edge_site_id": "a4a36874-c41b-4295-9fd5-6823864fd564",
    "effected_at": "2022-01-19T02:59:25Z",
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
    "resource_spec_code": "ies.blockstorage.gear1",
    "status": "AVAILABLE",
    "storage_type": "SAS",
    "updated_at": "2022-01-18T02:59:56.5601Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
