# ListFlowLogs

Query the flow log list under the enterprise router instance

- Service: ER (ER)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-router/{{er_id}}/flow-logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --er_id
    required    string    path    Enterprise router ID
  --limit
    optional    integer    query    Number of records on each page.
    Value range: 0 to 2000
  --marker
    optional    string    query    ID of the last enterprise router on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with limit.
  --resource_id
    optional    array    query    Resource id corresponding to the attachments
  --resource_type
    optional    string    query    The type of resource collected
  --sort_dir
    optional    array    query    Sorting order, including **asc** (ascending order) and **desc** (descending order). The default value is **asc**.
  --sort_key
    optional    array    query    Sort by ID, name, or state. By default, ID is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ER ListFlowLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER ListFlowLogs --skeleton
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
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "resource_id": [
      "value1"
    ],
    "resource_type": "value",
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ER ListFlowLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  flow_logs.[N].id
    string    flow log ID
  flow_logs.[N].name
    string    flow log name
  flow_logs.[N].description
    string    flow log description
  flow_logs.[N].project_id
    string    Flow log task creator project ID
  flow_logs.[N].resource_type
    string    The type of resource collected:attachment
  flow_logs.[N].resource_id
    string    collected resources ID
  flow_logs.[N].log_group_id
    string    log group ID
  flow_logs.[N].log_stream_id
    string    log stream ID
  flow_logs.[N].log_store_type
    string    log store type
  flow_logs.[N].log_aggregation_interval
    integer    log aggregation interval, unit s, value range 60-600
  flow_logs.[N].created_at
    string    created time
  flow_logs.[N].updated_at
    string    updated time
  flow_logs.[N].state
    string    Log resource state:pending|available|modifying|deleting|deleted|failed
  flow_logs.[N].enabled
    boolean    log switch:true|false
  request_id
    string    request ID
  total_count
    integer    Total count
  page_info.next_marker
    string    Marker of the next page. If the value is empty, the resource is on the last page.
  page_info.current_count
    integer    Number of resources in the list
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flow_logs": [
    {
      "created_at": "2020-03-11T15:13:31Z",
      "description": "ER flow log",
      "domain_id": "0605767a9980d5762fbcc00b3537e757",
      "enabled": true,
      "id": "b216bc1d-5963-41a7-89f9-779a5128c5ac",
      "log_aggregation_interval": 600,
      "log_group_id": "0139393c-eeb2-49f0-bbd4-c5faec6b1497",
      "log_store_type": "LTS",
      "log_stream_id": "d22c3b44-2f71-470f-83f3-96a8af6956ad",
      "name": "flow_log",
      "project_id": "0605767a9980d5762fbcc00b3537e757",
      "resource_id": "6f83b848-8331-4271-ac0c-ef94b7686402",
      "resource_type": "attachment",
      "state": "available",
      "updated_at": "2022-03-11T15:13:31Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "1"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
