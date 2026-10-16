# ShowTableMetaInfo

This API is used to query table information of an instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/table-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --instance_id
    required    string    path    Instance ID.
  --database_name
    optional    string    query    Database name.
  --table_name
    optional    string    query    Data table name.
```

## Examples

1. Run `hcloud GaussDB ShowTableMetaInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowTableMetaInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "table_name": "value"
  }
}
```

```bash
hcloud GaussDB ShowTableMetaInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  table_meta_infos.[N].column_type
    string    Data type of a column.
  table_meta_infos.[N].extra
    string    Extra information, for example, whether the column is an auto-increment column.
  table_meta_infos.[N].is_nullable
    string    Whether the column data can be **NULL**.
  table_meta_infos.[N].column_default
    string    Default value of a column.
  table_meta_infos.[N].column_key
    string    Whether the column is an index column.
  table_meta_infos.[N].column_name
    string    Column name.
  table_names.[N]
    array<string>    Table names.
  database_names.[N]
    array<string>    Database names.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "database_names": [],
  "table_meta_infos": [
    {
      "columnDefault": "None",
      "columnKey": "",
      "columnName": "age",
      "columnType": "int unsigned",
      "extra": "",
      "isNullable": true
    },
    {
      "columnDefault": "None",
      "columnKey": "PRI",
      "columnName": "id",
      "columnType": "int unsigned",
      "extra": "",
      "isNullable": false
    },
    {
      "columnDefault": "None",
      "columnKey": "",
      "columnName": "is_warhor",
      "columnType": "tinyint(1)",
      "extra": "",
      "isNullable": true
    },
    {
      "columnDefault": "None",
      "columnKey": "",
      "columnName": "name",
      "columnType": "varchar(32)",
      "extra": "",
      "isNullable": true
    }
  ],
  "table_names": []
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
