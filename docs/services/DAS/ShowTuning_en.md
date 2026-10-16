# ShowTuning

This API is used to obtain diagnosis results.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/tuning/{{message_id}}/show-tuning-result`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --connection_id
    required    string    path    Connection ID
  --message_id
    required    string    path    Diagnosis message ID
```

## Examples

```bash
hcloud DAS ShowTuning --cli-profile=profileName --project_id=value --connection_id=value --message_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tune_result.message_id
    string    messageId
  tune_result.status_code
    string    Status code
  tune_result.error_code
    string    Error code
  tune_result.error_message
    string    Error message
  tune_result.index_advice.[N].schema_name
    string    Schema name
  tune_result.index_advice.[N].table_name
    string    Table name
  tune_result.index_advice.[N].index_name
    string    Index name
  tune_result.index_advice.[N].columns.[N]
    array<string>    Column
  tune_result.index_advice.[N].unique
    boolean    Whether the field is unique.
  tune_result.index_advice.[N].track_id
    string    Tracking ID
  tune_result.index_advice.[N].quality
    object    Quality
  tune_result.index_advice.[N].ddl_add_index
    string    Index to be added to DDL statements
  tune_result.tuning_advice.[N]
    array<string>    Diagnosis suggestion
  tune_result.formatted_sql
    string    Formatting a SQL statement
  tune_result.original_sql
    string    Original SQL
  tune_result.explain.[N].id
    integer    Sequence number of the SELECT statement
  tune_result.explain.[N].select_type
    string    Type of the SELECT statement
  tune_result.explain.[N].table
    string    Table sequence suggested by the SQL optimizer
  tune_result.explain.[N].type
    string    Access type of the row in the table, ordered from the best type to the worst (null>system>const>eq_ref>ref>range>index>all).
  tune_result.explain.[N].possible_keys
    string    Index that helps find the required row.
  tune_result.explain.[N].key
    string    Index actually used by SQL Optimizer to minimize query costs.
  tune_result.explain.[N].key_len
    string    Length (bytes) of the index in the key column.
  tune_result.explain.[N].ref
    string    Column or constant for querying data using the index in the key column.
  tune_result.explain.[N].rows
    integer    Length (bytes) of the index in the key column.
  tune_result.explain.[N].filtered
    number    Additional information for SQL parsing:When USING INDEX is displayed, the SQL statement uses a covering index that provides better query performance. When USING FILESORT, USING TEMPORARY, or USING WHERE is used, optimizing the query is required.
  tune_result.explain.[N].extra
    string    Additional information for SQL parsing:When USING INDEX is displayed, the SQL statement uses a covering index that provides better query performance. When USING FILESORT, USING TEMPORARY, or USING WHERE is used, optimizing the query is required.
  tune_result.tb_pos_infos.[N].schema_name
    string    Schema name
  tune_result.tb_pos_infos.[N].origin_name
    string    Original name
  tune_result.tb_pos_infos.[N].name
    string    Name
  tune_result.tb_pos_infos.[N].start
    integer    Start
  tune_result.tb_pos_infos.[N].end
    integer    End
  tune_result.feedback_infos.id
    string    Sequence number
  tune_result.feedback_infos.project_id
    string    Project ID
  tune_result.feedback_infos.message_id
    string    Unique ID of a task message
  tune_result.feedback_infos.feedback_grade
    string    Feedback level
  tune_result.feedback_infos.feedback_content
    string    Feedback content
  tune_result.feedback_infos.gmt_created
    integer    Creation time
  tune_result.feedback_infos.gmt_modified
    integer    Modification time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tune_result": {
    "error_code": "string",
    "error_message": "string",
    "explain": [
      {
        "extra": "string",
        "filtered": 0,
        "id": 0,
        "key": "string",
        "key_len": "string",
        "possible_keys": "string",
        "ref": "string",
        "rows": 0,
        "select_type": "string",
        "table": "string",
        "type": "string"
      }
    ],
    "feedback_infos": {
      "feedback_content": "string",
      "feedback_grade": "string",
      "gmt_created": 0,
      "gmt_modified": 0,
      "id": "string",
      "message_id": "string",
      "project_id": "string"
    },
    "formatted_sql": "string",
    "index_advice": [
      {
        "columns": [
          "string"
        ],
        "ddl_add_index": "string",
        "index_name": "string",
        "quality": {},
        "schema_name": "string",
        "table_name": "string",
        "track_id": "string",
        "unique": true
      }
    ],
    "message_id": "string",
    "original_sql": "string",
    "status_code": "string",
    "tb_pos_infos": [
      {
        "end": 0,
        "name": "string",
        "origin_name": "string",
        "schema_name": "string",
        "start": 0
      }
    ],
    "tuning_advice": [
      "string"
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
