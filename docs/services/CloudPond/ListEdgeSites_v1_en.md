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
  --availability_zone_id.[N]
    optional    array<string>    query    Search by[ edge AZ](tag:hws) ID.
  --enterprise_project_id.[N]
    optional    array<string>    query    Enterprise project ID. This parameter can be used to query the edge sites associated with an enterprise project.
    The value is **0** or a string that contains a maximum of 36 characters in UUID format with hyphens (-). 0 indicates the default enterprise project.
    To query the edge sites associated with all enterprise projects of the user, set this parameter to all_granted_eps.
    If the parameter is not set, all edge sites will be queried.
  --id.[N]
    optional    array<string>    query    Search by[ edge site](tag:hws) ID. Sorting is supported.
  --limit
    optional    integer    query    Page size
  --marker
    optional    string    query    Pagination identifier
  --name.[N]
    optional    array<string>    query    Search by[ edge site](tag:hws) name (exact matching). Sorting is supported.
  --sort_dir.[N]
    optional    array<string>    query    Sorting order. The options are as follows:
    - desc: descending order
    - asc: ascending order
  --sort_key.[N]
    optional    array<string>    query    Pagination identifier
  --status.[N]
    optional    array<string>    query    Search by[ edge site](tag:hws) deployment status (exact matching).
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
    "availability_zone_id.[N]": [
      "value1"
    ],
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name.[N]": [
      "value1"
    ],
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ],
    "status.[N]": [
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
