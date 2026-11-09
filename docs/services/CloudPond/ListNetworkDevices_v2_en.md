# ListNetworkDevices

This API is used to query network devices.
[- This API supports fine-grained permissions for enterprise projects. For details, see ies:edgeSite:listNetworkDevices](tag:hws).

- Service: CloudPond (CloudPond)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/network-devices`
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
  --id
    optional    array    query    Filter by ID. Multiple values can be used for query in the format of *id=xxx&id=xxx*.
  --limit
    optional    integer    query    Page size
  --marker
    optional    string    query    Pagination identifier
  --status
    optional    array    query    Query by network device status. Multiple values are supported for query
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudPond ListNetworkDevices/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudPond ListNetworkDevices/v2 --skeleton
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
    "id": [
      "value1"
    ],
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
hcloud CloudPond ListNetworkDevices/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  network_devices.[N].id
    string    Network device resource ID
  network_devices.[N].domain_id
    string    Account ID
  network_devices.[N].edge_site_id
    string    SiteID
  network_devices.[N].name
    string    Name
  network_devices.[N].status
    string    - **PENDING_PAYMENT**: Pending payment
    - **DELIVERING**: Delivering
    - **USING**: Using
  network_devices.[N].offering_id
    string    Offering ID
  network_devices.[N].spec.id
    string    Network device specification ID.
  network_devices.[N].spec.name
    string    Network device specification name.
  network_devices.[N].spec.power
    integer    Device power (W).
  network_devices.[N].spec.unit
    integer    Device height (U spaces).
  network_devices.[N].spec.performance_type
    string    Usage
  network_devices.[N].market_options.charge_mode
    string    Billing mode.
    - **prepaid**: yearly/monthly
  network_devices.[N].market_options.prepaid_options.order_id
    string    Order ID
  network_devices.[N].market_options.prepaid_options.product_id
    string    Product ID
  network_devices.[N].market_options.prepaid_options.pay_mode
    string    Yearly/Monthly payment.
    - **FULL**: full upfront
    - **HALF**: half upfront
    - **PAID_BY_YEAR**: Yearly
    - **ZERO_PAID_BY_YEAR**: zero upfront, yearly
  network_devices.[N].market_options.strategies.[N].status
    string    O&M status:
    - **FREEZE**: frozen
  network_devices.[N].market_options.strategies.[N].scene
    string    Resource operations status:
    **ARREAR**: The account is in arrears.
    **POLICE**: public security.
    **ILLEGAL**: violation scenario.
    **VERIFY**: The resource is frozen because the user fails to pass the real-name authentication.
  network_devices.[N].market_options.strategies.[N].effect
    string    Resource operations:
    **DELETABLE**: deletable
    **UNDELETABLE**: unable to delete
  network_devices.[N].product_info.cloud_service_type
    string    Cloud service type.
  network_devices.[N].product_info.resource_type
    string    Resource type.
  network_devices.[N].product_info.resource_spec_code
    string    Resource code.
  network_devices.[N].location
    string    -
  network_devices.[N].location.rack_id
    string    Rack ID.
  network_devices.[N].location.start_index
    integer    Start U space.
  network_devices.[N].location.unit
    integer    U spaces.
  network_devices.[N].created_at
    string    Creation time.
  network_devices.[N].updated_at
    string    Update time
  page_info.next_marker
    string    Next page marker
  page_info.current_count
    integer    Number of records on the current page
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "network_devices": [
    {
      "created_at": "string",
      "domain_id": "string",
      "edge_site_id": "string",
      "id": "string",
      "location": {
        "rack_id": "string",
        "start_index": 0,
        "unit": 0
      },
      "market_options": {
        "charge_mode": "prepaid",
        "prepaid_options": {
          "order_id": "string",
          "pay_mode": "FULL",
          "product_id": "string"
        },
        "strategies": [
          {
            "effect": "UNDELETABLE",
            "scene": "ARREAR",
            "status": "FREEZE"
          }
        ]
      },
      "name": "string",
      "offering_id": "string",
      "product_info": {
        "cloud_service_type": "hws.service.type.ies",
        "resource_spec_code": "ies.blockstorage.gear1",
        "resource_type": "hws.resource.type.iesvolume"
      },
      "spec": {
        "id": "string",
        "name": "string",
        "performance_type": "string",
        "power": 0,
        "unit": 0
      },
      "status": "PENDING_PAYMENT",
      "updated_at": "string"
    }
  ],
  "page_info": {
    "current_count": 10,
    "next_marker": "d2405633-31ae-41a2-8859-a798388a7917"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
