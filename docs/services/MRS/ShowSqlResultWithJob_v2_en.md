# ShowSqlResultWithJob

This API is used to obtain results returned after the SQL statements for querying SparkSQL and SparkScript jobs in an MRS cluster are executed.

- Service: MRS (MRS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/job-executions/{{job_execution_id}}/sql-result`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details on how to obtain the cluster ID, see [Obtaining the Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
  --job_execution_id
    required    string    path    Job ID. For details on how to obtain the list of job IDs, see [Obtaining a Job ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
```

## Examples

```bash
hcloud MRS ShowSqlResultWithJob/v2 --cli-profile=profileName --project_id=value --cluster_id=value --job_execution_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "sql_results": {
    "0": [
      {
        "result": "succeed"
      }
    ],
    "1": [
      {
        "database": "default",
        "isTemporary": "false",
        "tableName": "src_wordcount"
      }
    ],
    "2": [
      {
        "result": "succeed"
      }
    ],
    "3": [
      {
        "result": "succeed"
      }
    ],
    "4": [
      {
        "id": 1,
        "name": "a"
      },
      {
        "id": "2",
        "name": "b"
      }
    ]
  }
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "0172",
  "error_msg": "Failed to collect SQL job results"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
