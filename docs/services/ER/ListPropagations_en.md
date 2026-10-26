# ListPropagations

This API is used to query route propagations.

- Service: ER (ER)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-router/{{er_id}}/route-tables/{{route_table_id}}/propagations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --er_id
    required    string    path    Enterprise router ID
  --route_table_id
    required    string    path    Route table ID
  --attachment_id.[N]
    optional    array<string>    query    Attachment ID
  --limit
    optional    integer    query    Number of records on each page.
    Value range: 0 to 2000
  --marker
    optional    string    query    ID of the last enterprise router on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with limit.
  --resource_type.[N]
    optional    array<string>    query    Attachment type:
    - **vpc**: VPC attachment
    - **vpn**: VPN gateway attachment
    - **vgw**: virtual gateway attachment
    - **peering**: peering connection attachment. A cloud connection is used to connect two enterprise routers from different regions.
  --sort_dir.[N]
    optional    array<string>    query    Sorting order, including **asc** (ascending order) and **desc** (descending order). The default value is **asc**.
  --sort_key.[N]
    optional    array<string>    query    Sort by ID, name, or state. By default, ID is used.
  --state.[N]
    optional    array<string>    query    Enterprise router status
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ER ListPropagations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER ListPropagations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "er_id": "value",
    "project_id": "value",
    "route_table_id": "value"
  },
  "query": {
    "attachment_id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "resource_type.[N]": [
      "value1"
    ],
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ],
    "state.[N]": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ER ListPropagations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "1"
  },
  "propagations": [
    {
      "attachment_id": "a5b7d209-dc02-4c46-a51f-805eadd3de64",
      "created_at": "2020-03-11T15:13:31Z",
      "er_id": "7dec531a-7714-11eb-9439-0242ac130002",
      "id": "915a14a6-867b-4af7-83d1-70efceb146f9",
      "resource_id": "4e5fe97c-82bc-432e-87d8-06d7e157dffa",
      "resource_type": "vpc",
      "route_policy": {
        "import_policy_id": ""
      },
      "route_table_id": "91c013e2-d65a-474e-9177-c3e1799ca726",
      "state": "pending",
      "updated_at": "2020-03-11T15:13:31Z"
    }
  ],
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
