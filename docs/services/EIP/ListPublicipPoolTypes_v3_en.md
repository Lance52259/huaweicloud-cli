# ListPublicipPoolTypes

This API is used to query all EIP pool types of a tenant.

- Service: EIP (EIP)
- API Version: v3
- Request: `GET /v3/{{project_id}}/eip/publicip-pool-types`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    optional    string    query    - Definition: Filter by description.
  --fields
    optional    string    query    - Definition: Field. Format: "fields=id&fields=name&..."
    - Supported fields: **id**, **name**, **size**, **used**, **project_id**, **status**, **billing_info**, **created_at**, **updated_at**, **type**, **shared**, **is_common**, **description**, **tags**, **enterprise_project_id**, **allow_share_bandwidth_types**, and **public_border_group**
  --id
    optional    string    query    - Definition: Filter by ID.
  --limit
    optional    integer    query    - Definition: Number of resources returned on each page.
    - Range: 1 to 2000
  --marker
    optional    string    query    - Definition: Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --name
    optional    string    query    - Definition: Filter by name.
  --public_border_group
    optional    string    query    - Definition: Filter by **public_border_group**.
  --size
    optional    integer    query    - Definition: Filter by size.
  --sort_dir
    optional    string    query    - Definition: Sorting direction.
    - Range:
      - **asc**: ascending order
      - **desc**: descending order
  --sort_key
    optional    string    query    - Definition: Sort. Format: "sort_key=id&sort_dir=asc"
    - Supported fields: **id**, **name**, **created_at**, **updated_at**, and **public_border_group**
  --status
    optional    string    query    - Definition: Filter by status.
  --type
    optional    string    query    - Definition: Filter by type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP ListPublicipPoolTypes/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP ListPublicipPoolTypes/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": "value",
    "fields": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "public_border_group": "value",
    "size": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP ListPublicipPoolTypes/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  publicip_pools.[N].id
    string    public IP address pool ID
  publicip_pools.[N].name
    string    name of the public IP address pool
  publicip_pools.[N].status
    string    status
  publicip_pools.[N].type
    string    value. The value can be spec_bgp (discrete dynamic) or spec_sbgp (discrete static).
  publicip_pools.[N].description
    string    description
  publicip_pools.[N].project_id
    string    tenant ID
  publicip_pools.[N].size
    integer    pool size
  publicip_pools.[N].used
    integer    indicates the number of used IP addresses.
  publicip_pools.[N].created_at
    string    create time of the public IP address pool
  publicip_pools.[N].updated_at
    string    update time of the public IP address pool
  publicip_pools.[N].billing_info.order_id
    string    order information
  publicip_pools.[N].billing_info.product_id
    string    product ID
  publicip_pools.[N].public_border_group
    string    Function description: center or edge. The value of public IP address pool is center.
  publicip_pools.[N].shared
    boolean    Function description: whether to share
  publicip_pools.[N].is_common
    boolean    Function description: public pool
  publicip_pools.[N].tags.[N].key
    string    Function description: key. The key value of the same resource must be unique.
  publicip_pools.[N].tags.[N].value
    string    function description: list of values.
  publicip_pools.[N].enterprise_project_id
    string    Specifies the ID of an enterprise project. The value can contain a maximum of 36 bytes, in UUID format with hyphens (-), or in the string "0". When creating an EIP, bind the EIP to an enterprise project ID.
  publicip_pools.[N].allow_share_bandwidth_types.[N]
    array<string>    Function description: Indicates the list of shared bandwidth types to which the public IP address can be added. If the list is empty, the list is displayed.
    The public IP address cannot be added to any shared bandwidth.
    Constraint: The public IP address can be added only to the shared bandwidth of the bandwidth type.
  request_id
    string    Request ID
  page_info.previous_marker
    string    indicates the marker value of the previous page when the page is turned.
  page_info.next_marker
    string    indicates the marker value of the next page when the page is turned.
  page_info.current_count
    integer    total number of data on the current page
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "previous_marker": "f588ccfa-8750-4d7c-bf5d-2ede24414706"
  },
  "publicip_pools": [
    {
      "type": "spec_bgp"
    }
  ],
  "request_id": "4a06c169-cc67-4d94-a786-2d70ef09b100"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
