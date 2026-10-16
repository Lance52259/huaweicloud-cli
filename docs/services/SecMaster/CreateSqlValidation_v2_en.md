# CreateSqlValidation

This API is used to create an SQL verification.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/sql/validation`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --script
    required    string    body    Job script.
```

## Examples

```bash
hcloud SecMaster CreateSqlValidation/v2 --cli-profile=profileName --project_id=value --workspace_id=value --script=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  sources.[N].project_id
    string    Project ID.
  sources.[N].workspace_id
    string    Workspace ID.
  sources.[N].table_id
    string    UUID
  sources.[N].table_name
    string    Table name.
  sources.[N].table_alias
    string    Table alias.
  sources.[N].directory
    string    Directory group.
  sources.[N].description
    string    Table description.
  sources.[N].category
    string    **Definition**
    Table type.
    - **STREAMING**: streaming
    **INDEX**: index.
    - **APPLICATION**: application
    - **TENANT_OBS**: tenant object storage
    - **LAKE**: data lake
    
    **Constraints**
    N/A
    **Range**
    - **STREAMING**
    - INDEX
    - APPLICATION
    - TENANT_OBS
    - LAKE
    
    **Default Value**
    N/A
  sources.[N].lock_status
    string    **Definition**
    Table lock status.
    - **LOCKED**: locked
    - **UNLOCKED**: unlocked
    
    **Constraints**
    N/A
    **Range**
    - LOCKED
    - UNLOCKED
    
    **Default Value**
    N/A
  sources.[N].process_status
    string    **Definition**
    Table processing status.
    - **COMPLETED**: completed
    - **CREATING**: being created
    - **UPDATING**: being updated
    - **DELETING**: being deleted
    - **TRUNCATING** being cleared
    - **CREATE_FAILED**: creation failed
    - **UPDATING_FAILED**: update failed
    - **DELETING_FAILED**: deletion failed
    - **TRUNCATE_FAILED**: clearing failed
    
    **Constraints**
    N/A
    **Range**
    - COMPLETED
    - CREATING
    - UPDATING
    - DELETING
    - TRUNCATING
    - CREATE_FAILED
    - UPDATING_FAILED
    - DELETING_FAILED
    - TRUNCATE_FAILED
    
    **Default Value**
    N/A
  sources.[N].process_error
    string    **Definition**
    Table processing error.
    - **NONE**
    
    **Constraints**
    N/A
    **Range**
    - NONE
    
    **Default Value**
    N/A
  sources.[N].edit_type
    string    **Definition**
    Table editing type.
    - **MODIFIABLE**: modifiable. The table can be modified.
    - **APPENDED**: appendable. The original content of the table cannot be modified, but new content can be added to the table.
    - **LOCKED**: locked. The table is completely locked and cannot be modified.
    
    **Constraints**
    N/A
    **Range**
    - MODIFIABLE
    - APPENDED
    - LOCKED
    
    **Default Value**
    N/A
  sources.[N].format
    string    **Definition**
    Table format.
    - **JSON**: JSON
    -**DEBEZIUM_JSON**: Debezium JSON
    - **CSV**: CSV
    - **PARQUET**: PARQUET
    - **ORC** ORC
    
    **Constraints**
    N/A
    **Range**
    - JSON
    - DEBEZIUM_JSON
    - CSV
    - PARQUET
    - ORC
    
    **Default Value**
    N/A
  sources.[N].rw_type
    string    **Definition**
    Table read/write type.
    - **READ_ONLY**: read-only
    - **READ_WRITE**: read and write
    - **WRITE_ONLY**: write-only
    
    **Constraints**
    N/A
    **Range**
    - READ_ONLY
    - READ_WRITE
    - WRITE_ONLY
    
    **Default Value**
    N/A
  sources.[N].owner_type
    string    **Definition**
    Owner type.
    - **SYSTEM**: system
    - **USER**: user
    - **SYSTEM_ALLOWED_DELETE**: can be deleted by the system
    - **USER_ALLOWED_DELETE**: can be deleted by the user
    
    **Constraints**
    N/A
    **Range**
    - SYSTEM
    - USER
    - SYSTEM_ALLOWED_DELETE
    - USER_ALLOWED_DELETE
    
    **Default Value**
    N/A
  sources.[N].data_layering
    string    **Definition**
    Data layers.
    - **ODS**: operation data storage layer
    - **DWS**: data warehouse service layer
    - **ADS**: application data service layer
    
    **Constraints**
    N/A
    **Range**
    - ODS
    - DWS
    - ADS
    
    **Default Value**
    N/A
  sources.[N].data_classification
    string    **Definition**
    Data classification.
    - **FACTUAL_DATA**: factual data
    - **DIMENSION_DATA**: dimension data
    
    **Constraints**
    N/A
    **Range**
    - FACTUAL_DATA
    - DIMENSION_DATA
    
    **Default Value**
    N/A
  sources.[N].create_time
    integer    Timestamp, in ms.
  sources.[N].update_time
    integer    Timestamp, in ms.
  sources.[N].delete_time
    integer    Timestamp, in ms.
  sources.[N].store_size_in_bytes
    integer    Used storage capacity.
  modes.[N]
    array<string>    **Definition**
    SQL mode.
    - **STREAMING**: streaming processing
    - **BATCH**: batch processing
    
    **Constraints**
    N/A
    **Range**
    - **STREAMING**
    - BATCH
    
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
