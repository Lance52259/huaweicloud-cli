# ListFlowLogs

Query the flow log list under the enterprise router instance

- Service: ER (ER)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-router/{{er_id}}/flow-logs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --resource_id.[N]
    optional    array<string>    query    Resource id corresponding to the attachments
  --resource_type
    optional    string    query    The type of resource collected
  --sort_dir.[N]
    optional    array<string>    query    Sorting order, including **asc** (ascending order) and **desc** (descending order). The default value is **asc**.
  --sort_key.[N]
    optional    array<string>    query    Sort by ID, name, or state. By default, ID is used.
```

## Examples

1. Run `hcloud ER ListFlowLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER ListFlowLogs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "er_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "resource_id.[N]": [
      "value1"
    ],
    "resource_type": "value",
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud ER ListFlowLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
