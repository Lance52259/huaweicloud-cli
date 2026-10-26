# ListWorkflowExecutions

This API is used to query the instances of a flow.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/workflows/{{workflow_id}}/executions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workflow_id
    required    string    path    Flow ID.
  --end_time
    optional    string    query    Query end time (UTC). If the end time is not specified, it is three days later than the start time. If neither of them is set, data of the last three days is queried by default.
  --limit
    optional    integer    query    Number of items displayed on each page. The maximum value is 200. Excessive records will not be returned.
  --offset
    optional    integer    query    Offset of pagination. The default value is 0.
    A value less than 0 will be taken as 0.
  --start_time
    optional    string    query    Query start time (UTC). If the start time is not specified, it is three days earlier than the end time.
  --status
    optional    string    query    Instance status.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph ListWorkflowExecutions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph ListWorkflowExecutions --skeleton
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
    "start_time": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph ListWorkflowExecutions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  executions.[N].workflow_id
    string    Flow ID.
  executions.[N].workflow_urn
    string    Flow URN. Format:urn:fss:<region_id>:<project_id>:workflow:\<package\>:<workflow_name>:\<version\>Currently, package and version can only be set to default and latest, respectively.
  executions.[N].execution_id
    string    Flow instance ID.
  executions.[N].status
    string    Flow instance execution status.
  executions.[N].begin_time
    string    Flow instance creation time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
  executions.[N].end_time
    string    Flow instance end time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
  executions.[N].last_update_time
    string    Flow instance last update time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
  executions.[N].created_by
    string    Flow instance creator.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
