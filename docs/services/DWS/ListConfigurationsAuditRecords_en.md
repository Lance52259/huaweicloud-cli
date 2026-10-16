# ListConfigurationsAuditRecords

This API is used to query parameter modification audit records.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/clusters/{{cluster_id}}/configurations/audit-records`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DWS ListConfigurationsAuditRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ListConfigurationsAuditRecords --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud DWS ListConfigurationsAuditRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
