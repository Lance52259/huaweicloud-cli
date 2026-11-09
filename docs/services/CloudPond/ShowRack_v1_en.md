# ShowRack

This API is used to view rack details.
[- This API supports fine-grained permissions for enterprise projects. For details, see ies:rack:get](tag:hws).

- Service: CloudPond (CloudPond)
- API Version: v1
- Request: `GET /v1/{{domain_id}}/racks/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
  --id
    required    string    path    Rack ID
```

## Examples

```bash
hcloud CloudPond ShowRack/v1 --cli-profile=profileName --domain_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  rack.id
    string    Rack ID
  rack.name
    string    Rack name
  rack.edge_site_id
    string    Edge site ID
  rack.rack_category_id
    string    Rack category ID
  rack.rack_type
    string    Rack type
  rack.status
    string    Rack status
    - **CREATING**: Resources are being created.
    - **AVAILABLE**: Resources are available.
    - **EXPANDING**: Resources are being expanded.
    - **PENDING_PAYMENT**: Resources are to be paid for.
  rack.storage_assigned_size
    integer    Allocated storage
  rack.description
    string    Rack description
  rack.rack_sn_no
    string    Rack SN
  rack.rack_location_no
    string    Rack location number
  rack.created_at
    string    Time when the rack was created
  rack.updated_at
    string    Time when the rack was updated
  rack.effected_at
    string    Time when the rack took effect
  rack.market_options.charge_mode
    string    Billing mode.
    - **prepaid**: yearly/monthly
  rack.market_options.prepaid_options.order_id
    string    Order ID
  rack.market_options.prepaid_options.product_id
    string    Product ID
  rack.market_options.prepaid_options.pay_mode
    string    Yearly/Monthly payment.
    - **FULL**: full upfront
    - **HALF**: half upfront
    - **PAID_BY_YEAR**: Yearly
    - **ZERO_PAID_BY_YEAR**: zero upfront, yearly
  rack.market_options.strategies.[N].status
    string    O&M status:
    - **FREEZE**: frozen
  rack.market_options.strategies.[N].scene
    string    Resource operations status:
    - **ARREAR**: The account is in arrears.
    **POLICE**: public security.
    **ILLEGAL**: violation scenario.
    **VERIFY**: The resource is frozen because the user fails to pass the real-name authentication.
  rack.market_options.strategies.[N].effect
    string    Resource operations:
    **DELETABLE**: deletable
    **UNDELETABLE**: unable to delete
  rack.compute_unit.[N].flavor_type
    string    Compute specification, for example, C6
  rack.compute_unit.[N].count
    integer    Number of compute units
  rack.storage_unit.storage_type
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
  rack.storage_unit.capacity
    integer    Storage pool size (TB)
  rack.storage_unit.gears.[N]
    array<integer>    Storage pool size[ (TB)
  rack.storage_unit.flavor_type
    string    Flavor (for example: highio-4T)
  rack.storage_unit.count
    integer    Number of storage nodes
  rack.rack_info.power
    integer    Rack power (w)
  rack.rack_info.size
    string    Rack size, for example, 100\\*200\\*200 (cm)
  rack.rack_info.has_lock
    boolean    Whether rack locks configured
  rack.product_info.cloud_service_type
    string    Cloud service type.
  rack.product_info.resource_type
    string    Resource type.
  rack.product_info.resource_spec_code
    string    Resource code
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rack": {
    "compute_unit": [
      {
        "count": 4,
        "flavor_type": "C6"
      },
      {
        "count": 1,
        "flavor_type": "Pi2"
      }
    ],
    "created_at": "2022-01-18T02:56:02.759098Z",
    "description": null,
    "edge_site_id": "a4a36874-c41b-4295-9fd5-6823864fd564",
    "effected_at": "2022-01-19T02:59:25Z",
    "id": "fe89570e-da65-4a4d-a64b-03231257dd96",
    "market_options": {
      "charge_mode": "prepaid",
      "prepaid_options": {
        "order_id": "CS2201181056V3SK6",
        "pay_mode": "FULL",
        "product_id": "OFFI645544463633592326"
      }
    },
    "name": "basic-absuv",
    "rack_category_id": "47ac059f-5df3-422b-b08a-eabba8c01980",
    "rack_info": {
      "has_lock": true,
      "power": 6000,
      "size": "600mm*1200mm*2000mm (W*D*H)"
    },
    "rack_location_no": "rack_location_no",
    "rack_sn_no": "rack_sn_no",
    "rack_type": "BASIC",
    "status": "AVAILABLE",
    "storage_assigned_size": 36,
    "storage_unit": {
      "capacity": 144,
      "count": 1,
      "flavor_type": "string",
      "gears": [
        36,
        72,
        108,
        144
      ],
      "storage_type": "SAS"
    },
    "updated_at": "2022-01-18T02:59:56.559151Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
