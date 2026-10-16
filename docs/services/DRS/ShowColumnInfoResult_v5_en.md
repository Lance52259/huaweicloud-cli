# ShowColumnInfoResult

This API is used to obtain the column information about a specified database table.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/job/{{job_id}}/columns`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --query_id
    required    string    query    ID of the column information collection request for a specified database table, which is returned by the API for submitting the column information collection of a specified database table.
  --limit
    optional    integer    query    Maximum number of records that can be returned.
  --offset
    optional    integer    query    Offset. The records after this offset will be queried.
```

## Examples

1. Run `hcloud DRS ShowColumnInfoResult/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ShowColumnInfoResult/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "query_id": "value"
  }
}
```

```bash
hcloud DRS ShowColumnInfoResult/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].db_name
    string    Database name.
  results.[N].schema_name
    string    Schema name.
  results.[N].table_name
    string    Table name.
  results.[N].column_infos.[N].column_name
    string    Column name.
  results.[N].column_infos.[N].column_type
    string    Column type.
  results.[N].column_infos.[N].primary_key_or_unique_index
    string    Primary key or unique index.
  results.[N].column_infos.[N].column_mapped_name
    string    Mapped column name.
  results.[N].column_infos.[N].is_filtered
    boolean    Whether the column is filtered.
  results.[N].column_infos.[N].is_partition_key
    boolean    Whether the column is a partition column.
  results.[N].total_count
    integer    Total number of database column records, which is irrelevant to pagination and is used only as a return body parameter.
  total_count
    integer    Total number of items in the list, which is irrelevant to pagination.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "column_infos": [
        {
          "column_mapped_name": null,
          "column_name": "id",
          "column_type": "NUMBER",
          "is_filtered": false,
          "is_partition_key": false,
          "primary_key_or_unique_index": "PRI"
        },
        {
          "column_mapped_name": null,
          "column_name": "C1",
          "column_type": "VARCHAR2",
          "is_filtered": false,
          "is_partition_key": false,
          "primary_key_or_unique_index": ""
        },
        {
          "column_mapped_name": null,
          "column_name": "C2",
          "column_type": "VARCHAR2",
          "is_filtered": false,
          "is_partition_key": false,
          "primary_key_or_unique_index": ""
        }
      ],
      "db_name": "testdb02",
      "table_name": "test5",
      "total_count": 3
    }
  ],
  "total_count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job ID."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
