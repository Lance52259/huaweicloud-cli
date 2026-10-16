# ShowSupportObjectType

This API is used to query information such as the object selection type, column mapping, and object type that can be searched for supported by a task.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/object/support`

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
```

## Examples

```bash
hcloud DRS ShowSupportObjectType/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_full_trans_support_object
    boolean    Whether objects can be selected for a full task.
  is_incre_trans_support_object
    boolean    Whether objects can be selected for an incremental task.
  is_full_incre_trans_support_object
    boolean    Whether objects can be selected for a full+incremental task.
  support_object_import_engine.[N]
    array<string>    DB engine that supports object file import.
  is_support_column_mapping
    boolean    Whether column mapping is supported.
  is_database_support_search
    boolean    Whether the database supports data search.
  is_schema_support_search
    boolean    Whether the schema supports data search.
  is_table_support_search
    boolean    Whether the table supports data search.
  file_size
    string    Maximum size of a file that can be imported.
  previous_select
    string    Mode in which objects are migrated or synchronized last time.
    - srcImportObject: The object file import mode is selected for the task last time.
  import_level
    string    Object import type.
    - table: table-level import.
    - database: database-level import.
  is_import_cloumn
    boolean    The value can be one of the following:
    - true: The column processing mode selected last time for the current task is automatic import.
    - false or empty: The column processing mode selected last time for the current task is manual selection.
  import_mapping_type
    string    File import mapping scenario.
    - table_mapping
    - topic_mapping
  is_import_unique_key
    boolean    Whether the unique key information is imported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "file_size": "5.0",
  "is_database_support_search": true,
  "is_full_incre_trans_support_object": false,
  "is_full_trans_support_object": false,
  "is_incre_trans_support_object": false,
  "is_support_column_mapping": false,
  "is_table_support_search": true,
  "support_object_import_engines": [
    "oracle-to-mrsKafka",
    "oracle-to-kafka"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
