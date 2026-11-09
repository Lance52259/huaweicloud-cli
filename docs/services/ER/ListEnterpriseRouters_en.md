# ListEnterpriseRouters

This API is used to query enterprise routers.

- Service: ER (ER)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-router/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    array    query    Enterprise project ID
  --id
    optional    array    query    Query by resource ID. Multiple resources can be queried at a time.
  --limit
    optional    integer    query    Number of records on each page.
    Value range: 0 to 2000
  --marker
    optional    string    query    ID of the last enterprise router on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with limit.
  --owned_by_self
    optional    boolean    query    Filter whether the resource belongs to the current tenant; when the value is true, only check the resources belonging to the current tenant, excluding shared resources; when it is false, check the current tenant and the resources shared to the tenant;
  --resource_id
    optional    array    query    Attachment resource IDs
  --sort_dir
    optional    array    query    Sorting order, including **asc** (ascending order) and **desc** (descending order). The default value is **asc**.
  --sort_key
    optional    array    query    Sort by ID, name, or state. By default, ID is used.
  --state
    optional    array    query    Enterprise router status
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ER ListEnterpriseRouters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER ListEnterpriseRouters --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "owned_by_self": true,
    "resource_id": [
      "value1"
    ],
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ],
    "state": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ER ListEnterpriseRouters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].id
    string    Enterprise router ID
  instances.[N].name
    string    Enterprise router name
  instances.[N].description
    string    Supplementary information about an enterprise router
  instances.[N].state
    string    Running status
  instances.[N].tags.[N].key
    string    Tag key. The value can contain a maximum of 36 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), and underscores (_).
  instances.[N].tags.[N].value
    string    Tag value. The value can contain a maximum of 43 Unicode characters, including uppercase letters, lowercase letters, digits, hyphens (-), underscores (_), periods (.).
  instances.[N].charge_mode
    string    Billing mode: Pay-per-use
  instances.[N].created_at
    string    Creation time
  instances.[N].updated_at
    string    Update time
  instances.[N].enterprise_project_id
    string    Enterprise project ID
  instances.[N].project_id
    string    Project ID
  instances.[N].asn
    integer    Enterprise router BGP ASN
  instances.[N].enable_default_propagation
    boolean    Whether to enable the Default Route Table Propagation function. The default value is false, indicating that the function is disabled.
  instances.[N].enable_default_association
    boolean    Whether to enable the Default Route Table Association function. The default value is false, indicating that the function is disabled.
  instances.[N].default_propagation_route_table_id
    string    Default propagation route table ID
  instances.[N].default_association_route_table_id
    string    Default association route table ID
  instances.[N].availability_zone_ids.[N]
    array<string>    AZs where the enterprise router is located
  instances.[N].auto_accept_shared_attachments
    boolean    Whether to automatically accept shared attachments. The default value is false, indicating that the function is disabled.
  instances.[N].domain_id
    string    domain id
  page_info.next_marker
    string    Marker of the next page. If the value is empty, the resource is on the last page.
  page_info.current_count
    integer    Number of resources in the list
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "asn": 64512,
      "auto_accept_shared_attachments": false,
      "availability_zone_ids": [
        "az1",
        "az2"
      ],
      "created_at": "2019-09-06 02:11:13Z",
      "default_association_route_table_id": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
      "default_propagation_route_table_id": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
      "description": "this is my first enterprise router",
      "enable_default_association": true,
      "enable_default_propagation": true,
      "enterprise_project_id": 0,
      "id": "94c2b814-99dc-939a-e811-ae84c61ea3ff",
      "name": "my_er",
      "project_id": "08d5a9564a704afda6039ae2babbef3c",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ],
      "updated_at": "2019-09-06 02:11:13Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "2"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
