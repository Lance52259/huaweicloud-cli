# ListFlinkSqlJobTemplates

This API is used to query Flink job templates. Currently, only user-defined templates can be queried.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/streaming/job-templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of returned data records. The default value is 10.
  --name
    optional    string    query    Template name.
  --offset
    optional    integer    query    Job offset.
  --order
    optional    string    query    Query result display mode. Value asc indicates that the query results are displayed in ascending order, and value desc indicates that the query results are displayed in descending order. The default value is desc.
  --tags
    optional    string    query    -
```

## Examples

1. Run `hcloud DLI ListFlinkSqlJobTemplates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListFlinkSqlJobTemplates --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order": "value",
    "tags": "value"
  }
}
```

```bash
hcloud DLI ListFlinkSqlJobTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": "true",
  "message": "Template list obtained.",
  "template_list": {
    "templates": [
      {
        "create_time": 1578748092000,
        "desc": "Quick Start Example",
        "job_type": "flink_sql_job",
        "name": "updatetest",
        "sql_body": "select * from source_table",
        "template_id": 2,
        "update_time": 1578748092000
      },
      {
        "create_time": 1577951045000,
        "desc": "qwe",
        "job_type": "flink_sql_job",
        "name": "we",
        "sql_body": "",
        "template_id": 1,
        "update_time": 1577951045000
      }
    ],
    "total_count": 2
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.1206",
  "error_msg": "Incorrect parameters for requesting the template list. Use correct parameters for requesting the template list. The values of offset and limit must be greater than or equal to 0."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
