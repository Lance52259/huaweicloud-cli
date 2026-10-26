# ListConfigurationsAuditRecords

This API is used to query parameter modification audit records.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/configurations/audit-records`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --action_time
    optional    integer    query    Task time
  --filter
    optional    string    query    Filtering criteria
  --filter_by
    optional    string    query    Filter configuration information
  --limit
    optional    integer    query    Number of records to be queried
  --offset
    optional    integer    query    Offset
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS ListConfigurationsAuditRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ListConfigurationsAuditRecords --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "action_time": 1,
    "filter": "value",
    "filter_by": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS ListConfigurationsAuditRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  records.[N].id
    string    ID
  records.[N].operator
    string    Operation
  records.[N].start_time
    string    Start time
  records.[N].end_time
    string    End time
  records.[N].status
    string    Running status
  records.[N].failed_reason
    string    Cause of failure
  count
    integer    Total number
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "records": [
    {
      "end_time": "2026-07-06T08:13:40.000Z",
      "failed_reason": "success",
      "id": "1",
      "operator": "dws_vb",
      "start_time": "2026-07-06T08:13:23.000Z",
      "status": "In-Sync"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
