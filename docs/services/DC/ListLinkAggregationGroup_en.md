# ListLinkAggregationGroup

This API is used to query the LAG list.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/link-aggregation-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id.[N]
    optional    array<string>    query    Specifies the enterprise project ID for querying instances.
  --fields.[N]
    optional    array<string>    query    Specifies the list of fields to be displayed.
  --id.[N]
    optional    array<string>    query    Specifies the resource ID for querying instances.
  --limit
    optional    integer    query    Specifies the number of records returned on each page.
    Value range: 1 to 2000
  --marker
    optional    string    query    Specifies the ID of the last resource record on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with **limit**.
  --sort_dir.[N]
    optional    array<string>    query    Specifies the sorting order of returned results. There are two options: **asc** (default) and **desc**.
  --sort_key
    optional    string    query    Specifies the sorting field.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC ListLinkAggregationGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListLinkAggregationGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC ListLinkAggregationGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "link_aggregation_groups": [
    {
      "admin_state_up": null,
      "apply_time": "2023-06-14T07:29:25.000Z",
      "create_time": "2023-06-14T07:29:25.000Z",
      "description": "to idc1",
      "device_id": "26.151.63.100",
      "enterprise_project_id": 0,
      "id": "a7c5ce8a-62a8-433e-94af-d1894effce59",
      "min_up_num": 1,
      "name": "Lag01-02",
      "public_border_group": null,
      "status": "DOWN",
      "tenant_id": "ed28c294165741faaeccab26913122a1",
      "work_mode": "Static"
    }
  ],
  "request_id": "9a4f4dfc4fb2fc101e65bba07d908535"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
