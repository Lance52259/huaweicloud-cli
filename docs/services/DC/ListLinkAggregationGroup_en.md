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
  --enterprise_project_id
    optional    array    query    Specifies the enterprise project ID for querying instances.
  --fields
    optional    array    query    Specifies the list of fields to be displayed.
  --id
    optional    array    query    Specifies the resource ID for querying instances.
  --limit
    optional    integer    query    Specifies the number of records returned on each page.
    Value range: 1 to 2000
  --marker
    optional    string    query    Specifies the ID of the last resource record on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with **limit**.
  --sort_dir
    optional    array    query    Specifies the sorting order of returned results. There are two options: **asc** (default) and **desc**.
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
    "enterprise_project_id": [
      "value1"
    ],
    "fields": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "id"
    ]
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

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
  link_aggregation_groups.[N].id
    string    Specifies the LAG ID.
  link_aggregation_groups.[N].tenant_id
    string    Specifies the project ID.
  link_aggregation_groups.[N].name
    string    Specifies the LAG name.
  link_aggregation_groups.[N].description
    string    Provides supplementary information about the LAG.
  link_aggregation_groups.[N].work_mode
    string    Specifies the negotiation mode of the LAG: static or LACP.
  link_aggregation_groups.[N].min_up_num
    integer    Specifies the lower threshold of active links in a LAG. When the number of active links is smaller than the lower threshold, the LAG status changes to **Down**.
  link_aggregation_groups.[N].device_id
    string    Specifies the ID of the device on which the LAG is used.
  link_aggregation_groups.[N].status
    string    Specifies the LAG status.
  link_aggregation_groups.[N].admin_state_up
    boolean    Specifies the administrative status of the LAG.
  link_aggregation_groups.[N].enterprise_project_id
    string    Specifies the ID of the enterprise project that the LAG belongs to.
  link_aggregation_groups.[N].apply_time
    string    Specifies the time when the LAG was requested. The UTC time format is *yyyy-MM-ddTHH:mm:ss.SSSZ*.
  link_aggregation_groups.[N].create_time
    string    Specifies the time when the LAG was created. The UTC time format is *yyyy-MM-ddTHH:mm:ss.SSSZ*.
  link_aggregation_groups.[N].delete_time
    string    Specifies the time when the LAG was deleted. The UTC time format is *yyyy-MM-ddTHH:mm:ss.SSSZ*.
  link_aggregation_groups.[N].public_border_group
    string    Specifies the public border group corresponding to the AZ where the LAG is used.
  page_info.previous_marker
    string    Specifies the marker of the previous page. The value is the resource UUID.
  page_info.current_count
    integer    Specifies the number of resources in the current list.
  page_info.next_marker
    string    Specifies the marker of the next page. The value is the resource UUID. If the value is empty, the resource is on the last page.
```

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
