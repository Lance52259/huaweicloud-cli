# DeleteTable

This API is used to delete a table.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/tables/{{table_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --table_id
    required    string    path    Table ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster DeleteTable/v2 --cli-profile=profileName --project_id=value --table_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  table_id
    string    Table ID.
  process_status
    string    **Definition**
    Handling status.
    - **COMPLETED**: completed.
    - **CREATING**: being created
    - **UPDATING**: being updated
    - **DELETING**: being deleted
    - **TRUNCATING** being cleared
    - **UPGRADING**: being upgraded
    - **CREATE_FAILED**: creation failed
    - **UPDATE_FAILED**: update failed
    - **DELETE_FAILED**: deletion failed
    - **TRUNCATE_FAILED**: clearing failed
    - **UPGRADE_FAILED**: upgrade failed
    
    **Constraints**
    N/A
    **Range**
    - COMPLETED
    - CREATING
    - UPDATING
    - DELETING
    - TRUNCATING
    - UPGRADING      
    - CREATE_FAILED
    - UPDATE_FAILED
    - DELETE_FAILED
    - TRUNCATE_FAILED
    - UPGRADE_FAILED
    
    **Default Value**
    N/A
  delete_time
    integer    Timestamp, in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
