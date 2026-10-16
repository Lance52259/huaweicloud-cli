# ListDbAgentJobHistorySteps

This API is used to query the historical execution steps of an agent job for a DB instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/db-jobs/histories/{{history_id}}/steps`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --history_id
    required    string    path    Historical execution record ID of a job.
  --instance_id
    required    string    path    Instance ID.
  --limit
    optional    integer    query    Number of records returned by a query.
  --offset
    optional    integer    query    Index offset. The query starts from the next piece of data indexed by this parameter.
```

## Examples

1. Run `hcloud RDS ListDbAgentJobHistorySteps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListDbAgentJobHistorySteps --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "history_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud RDS ListDbAgentJobHistorySteps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "steps": [
    {
      "message": "Executed as user: NT SERVICE\\\\SQLSERVERAGENT. The step succeeded.",
      "run_duration": "00:00:25",
      "run_status": "succeeded",
      "run_time": "2023-01-05T08:00:00+0000",
      "step_id": "1",
      "step_name": "Verify that automation is enabled."
    }
  ],
  "total_count": 1
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
