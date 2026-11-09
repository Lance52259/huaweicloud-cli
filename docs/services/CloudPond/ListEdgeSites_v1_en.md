# ListEdgeSites

This API is used to list edge sites.

- Service: CloudPond (CloudPond)
- API Version: v1
- Request: `GET /v1/{{domain_id}}/edge-sites`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
  --availability_zone_id
    optional    array    query    Search by[ edge AZ](tag:hws) ID.
  --enterprise_project_id
    optional    array    query    Enterprise project ID. This parameter can be used to query the edge sites associated with an enterprise project.
    The value is **0** or a string that contains a maximum of 36 characters in UUID format with hyphens (-). 0 indicates the default enterprise project.
    To query the edge sites associated with all enterprise projects of the user, set this parameter to all_granted_eps.
    If the parameter is not set, all edge sites will be queried.
  --id
    optional    array    query    Search by[ edge site](tag:hws) ID. Sorting is supported.
  --limit
    optional    integer    query    Page size
  --marker
    optional    string    query    Pagination identifier
  --name
    optional    array    query    Search by[ edge site](tag:hws) name (exact matching). Sorting is supported.
  --sort_dir
    optional    array    query    Sorting order. The options are as follows:
    - desc: descending order
    - asc: ascending order
  --sort_key
    optional    array    query    Pagination identifier
  --status
    optional    array    query    Search by[ edge site](tag:hws) deployment status (exact matching).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudPond ListEdgeSites/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudPond ListEdgeSites/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "availability_zone_id": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ],
    "status": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudPond ListEdgeSites/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  edge_sites.[N].id
    string    Edge site ID
  edge_sites.[N].domain_id
    string    Edge site account ID
  edge_sites.[N].name
    string    Edge site name
  edge_sites.[N].description
    string    Edge site description
  edge_sites.[N].region_id
    string    Edge site region ID
  edge_sites.[N].project_id
    string    Edge site project ID
  edge_sites.[N].availability_zone_id
    string    Edge site AZ ID
  edge_sites.[N].status
    string    Edge site deployment status
  edge_sites.[N].location.name
    string    Location name (discarded). This parameter will be invalid and will not be returned for new sites.
  edge_sites.[N].location.zone_code
    string    Area where the site is located.
  edge_sites.[N].location.address
    string    Deployment location.
  edge_sites.[N].location.description
    string    Location description
  edge_sites.[N].location.country
    string    Country of the site (gradually taken offline and replaced by **zone_code**).
  edge_sites.[N].location.province
    string    Province or state of the location.
  edge_sites.[N].location.city
    string    City or district of the location.
  edge_sites.[N].location.district
    string    District or county of the location.
  edge_sites.[N].location.condition
    string    District or county of the location.
  edge_sites.[N].location.condition.environment
    integer    Equipment room conditions at the location.
    The value can be:
    - **0**: None of the above.
    - **1**: This is a modular data center.
    - **2** The data center has earned national or industry-level certifications.
  edge_sites.[N].location.condition.space
    integer    Equipment room conditions at the location.
    The value can be:
    - **0**: None of the above.
    - **1**: This is a modular data center.
    - **2** The data center has earned national or industry-level certifications.
  edge_sites.[N].location.condition.transport
    integer    Equipment room conditions at the location.
    The value can be:
    - **0**: None of the above.
    - **1**: This is a modular data center.
    - **2** The data center has earned national or industry-level certifications.
  edge_sites.[N].location.condition.installation
    string    Rack installation.
    The value can be:
    - **UNCLEAR**: Unknown. A detailed evaluation is required.
    - **UNSUPPORT**: Rack installation is not allowed. Devices need to be installed in existing racks.
    - **SUPPORT**: Rack installation is allowed. New racks can be added to a rack group.
  edge_sites.[N].enterprise_project_id
    string    ID of the enterprise project that the edge site belongs to.
  edge_sites.[N].created_at
    string    Time when an edge site was created
  edge_sites.[N].updated_at
    string    Time when an edge site was updated
  page_info.next_marker
    string    Next page marker
  page_info.current_count
    integer    Number of records on the current page
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "edge_sites": [
    {
      "availability_zone_id": null,
      "created_at": "2022-04-15T07:59:20.641Z",
      "description": "The test site is located in Anhui.",
      "domain_id": "2b76febbe5d34eac85d26435c1f15809",
      "id": "cc89b1e5-521d-4a85-be83-e6f7217fc63e",
      "location": {
        "address": "Location of the test site: Yaohai District in Hefei, Anhui",
        "city": "Hefei",
        "condition": {
          "environment": 0,
          "installation": "SUPPORT",
          "space": 0,
          "transport": 0
        },
        "description": "Site information.",
        "district": "Yaohai",
        "province": "Anhui",
        "zone_code": "CN"
      },
      "name": "The test site.",
      "project_id": "060576838600d5762f2dc000470eb164",
      "region_id": "cn-north-4",
      "status": "initial",
      "updated_at": null
    }
  ],
  "page_info": {
    "current_count": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
