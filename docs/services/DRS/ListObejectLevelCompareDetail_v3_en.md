# ListObejectLevelCompareDetail

This API is used to query details about an object comparison task.

- Service: DRS (DRS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/jobs/{{job_id}}/object/compare/{{compare_type}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --compare_type
    required    string    path    Object type.
    - **DB**: database.
    - **TABLE**: table.
    - **VIEW**: view.
    - **EVENT**: event.
    - **ROUTINE**: stored procedure and function.
    **INDEX**: index.
    **TRIGGER**: trigger.
    - **SYNONYM**: synonym.
    - **FUNCTION**: function.
    - **PROCEDURE**: stored procedure.
    - **TYPE**: user-defined type.
    - **RULE**: rule.
    - **DEFAULT_TYPE**: default value.
    - **PLAN_GUIDE**: execution plan.
    - **CONSTRAINT**: constraint.
    - **FILE_GROUP**: file group.
    - **PARTITION_FUNCTION**: partition function.
    - **PARTITION_SCHEME**: partition scheme.
    - **TABLE_COLLATION**: table collation.
  --job_id
    required    string    path    Task ID.
  --compare_job_id
    optional    string    query    ID of a comparison task. If this parameter is not specified, the latest comparison task information is returned by default.
  --limit
    optional    integer    query    Number of records displayed on each page. The maximum value is **1000**.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be no less than 0.
```

## Examples

1. Run `hcloud DRS ListObejectLevelCompareDetail/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListObejectLevelCompareDetail/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "compare_type": "value",
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "compare_job_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DRS ListObejectLevelCompareDetail/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Comparison quantity.
  compare_detail.[N].source_db_name
    string    Source database name.
  compare_detail.[N].target_db_name
    string    Destination database name.
  compare_detail.[N].source_db_value
    string    Value in the source database.
  compare_detail.[N].target_db_value
    string    Value in the destination database.
  compare_detail.[N].status
    integer    Comparison result. The value **0** indicates that the result is inconsistent, the value **2** indicates that the result is consistent, and the value **3** indicates the comparison is incomplete.
  compare_detail.[N].error_message
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "compare_detail": [
    {
      "source_db_name": "db1",
      "source_db_value": "tb1",
      "status": 2,
      "target_db_name": "db1",
      "target_db_value": "tb1"
    }
  ],
  "count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Task not found. Check the task ID."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
