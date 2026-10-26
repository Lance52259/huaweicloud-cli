# ListRouteTables

This API is used to query route tables.

- Service: ER (ER)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-router/{{er_id}}/route-tables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --er_id
    required    string    path    Enterprise router ID
  --is_default_association_table
    optional    boolean    query    Whether the route table is the default association route table.
  --is_default_propagation_table
    optional    boolean    query    Whether the route table is the default propagation route table.
  --limit
    optional    integer    query    Number of records on each page.
    Value range: 0 to 2000
  --marker
    optional    string    query    ID of the last enterprise router on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with limit.
  --sort_dir.[N]
    optional    array<string>    query    Sorting order, including **asc** (ascending order) and **desc** (descending order). The default value is **asc**.
  --sort_key.[N]
    optional    array<string>    query    Sort by ID, name, or state. By default, ID is used.
  --state.[N]
    optional    array<string>    query    Status
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ER ListRouteTables --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER ListRouteTables --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "er_id": "value",
    "project_id": "value"
  },
  "query": {
    "is_default_association_table": true,
    "is_default_propagation_table": true,
    "limit": 1,
    "marker": "value",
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
hcloud ER ListRouteTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "1"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "route_tables": [
    {
      "description": "rtb-for-a",
      "id": "4ab54142-7c92-48ad-8288-77727a231052",
      "is_default_association": false,
      "is_default_propagation": false,
      "name": "my-router-table1",
      "state": "available",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ]
    },
    {
      "description": "rtb-for-b",
      "id": "4ab54142-7c92-48ad-8288-77727a231053",
      "is_default_association": false,
      "is_default_propagation": false,
      "name": "my-router-table2",
      "state": "available",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
