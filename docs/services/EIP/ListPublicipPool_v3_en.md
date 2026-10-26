# ListPublicipPool

Query all public IP address pool list

- Service: EIP (EIP)
- API Version: v3
- Request: `GET /v3/{{project_id}}/eip/publicip-pools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    optional    string    query    Filter by description
  --fields
    optional    array<string>    query    Display in the form of "fields=id&fields=name&..."
     Supported field：id/name/size/used/project_id/status/billing_info/created_at/updated_at/type/shared/is_common/description/tags/enterprise_project_id/allow_share_bandwidth_types/public_border_group
  --id
    optional    string    query    Filter by ID
  --limit
    optional    integer    query    number of returned records on each pageValue range: 0-2000, where 2000 is the difference item of a site. The specific value is determined by the site.
  --marker
    optional    string    query    ID of the resource at the start of the page query. If the value is empty, the resource at the first page is queried.
  --name
    optional    string    query    Filter by name
  --public_border_group
    optional    string    query    Filter by public_border_group
  --size
    optional    integer    query    Filter by size
  --sort_dir
    optional    string    query    Sort direction
     Value range：asc、desc
  --sort_key
    optional    string    query    Sort in the form of "sort_key=id&sort_dir=asc"
     Supported field：id/name/created_at/updated_at/public_border_group
  --status
    optional    string    query    Filter by status
  --type
    optional    string    query    Filter by type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP ListPublicipPool/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP ListPublicipPool/v3 --skeleton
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
    "fields": [
      "value1"
    ],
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
hcloud EIP ListPublicipPool/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
      "allow_share_bandwidth_types": [
        "share"
      ],
      "billing_info": {
        "order-id": "CS20081917179HW3H",
        "product-id": "00301-335034-0--0"
      },
      "created_at": "2020-07-17T09:25:53Z",
      "description": "test",
      "enterprise_project_id": 0,
      "id": "f588ccfa-8750-4d7c-bf5d-2ede24414706",
      "is_common": false,
      "name": "test_pool_xxx",
      "project_id": "8b7e35ad379141fc9df3e178bd64f55c",
      "public_border_group": "center",
      "shared": true,
      "size": 100,
      "status": "active",
      "type": "spec_bgp",
      "updated_at": "2020-07-17T09:25:53Z",
      "used": 20
    }
  ],
  "request_id": "4a06c169-cc67-4d94-a786-2d70ef09b100"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
