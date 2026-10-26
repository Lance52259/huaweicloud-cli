# ShowWorkflowExecutionForPage

Paging to get the list of execution instances of the specified function stream

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/workflows/{{workflow_id}}/executions-history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_id
    required    string    path    Flow ID.
  --limit
    required    integer    query    Pagination query, query the number of data pieces per page, value range: 1,2,3... 100
  --offset
    required    integer    query    Offset, indicating that the query starts from this offset, and the offset is greater than or equal to 0
  --end_time
    optional    string    query    Query end time, UTC time, format: YYYY-MM-DD hh: mm: ss. If the ending time is not filled in, the starting time shall be returned for 3 days without ending time. If none is filled in, data in the last 3 days will be queried by default.
  --start_time
    optional    string    query    Query start time, UTC time, format: YYYY-MM-DD hh: mm: ss. If the starting time is not filled in, the starting time shall be 3 days before the ending time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph ShowWorkflowExecutionForPage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph ShowWorkflowExecutionForPage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph ShowWorkflowExecutionForPage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of objects that meet the query conditions.
  size
    integer    Size of the returned objects.
  executions.[N].workflow_id
    string    Flow ID.
  executions.[N].execution_id
    string    Flow execution ID.
  executions.[N].status
    string    Flow execution status.
  executions.[N].begin_time
    string    start time(yyyy-MM-dd'T'HH:mm:ss'Z',UTC).
  executions.[N].end_time
    string    end time(yyyy-MM-dd'T'HH:mm:ss'Z',UTC).
  executions.[N].last_update_time
    string    last update time(yyyy-MM-dd'T'HH:mm:ss'Z',UTC).
  executions.[N].created_by
    string    -
  executions.[N].workflow_urn
    string    Flow execution urn.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
