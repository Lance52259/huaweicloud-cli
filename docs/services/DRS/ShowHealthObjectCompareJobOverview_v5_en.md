# ShowHealthObjectCompareJobOverview

This API is used to obtain the overview of an object-level health comparison.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/health-compare-jobs/object/{{compare_job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --compare_job_id
    required    string    path    ID of a comparison task.
  --job_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud DRS ShowHealthObjectCompareJobOverview/v5 --cli-profile=profileName --project_id=value --compare_job_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  compare_result.[N].type
    string    Object type. The value can be:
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
    - **EXTENSIONS**: extension.
  compare_result.[N].source_count
    integer    The number of comparison items in the source database.
  compare_result.[N].target_count
    integer    The number of comparison items in the destination database.
  compare_result.[N].status
    integer    Comparison result.
    - **0**: The data in the source database is inconsistent with that in the destination database.
    - **2**: The data in the source database is consistent with that in the destination database.
    - **3**: The comparison is not completed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "compare_result": [
    {
      "source_count": 1,
      "status": 2,
      "target_count": 1,
      "type": "DB"
    },
    {
      "source_count": 2,
      "status": 2,
      "target_count": 2,
      "type": "INDEX"
    },
    {
      "source_count": 2,
      "status": 2,
      "target_count": 2,
      "type": "TABLE"
    },
    {
      "source_count": 2,
      "status": 2,
      "target_count": 2,
      "type": "TABLE_COLLATION"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
