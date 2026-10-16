# ShowAnalysisScript

This API is used to view an analysis script.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/analysis-scripts/{{analysis_script_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --analysis_script_id
    required    string    path    Analysis script ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ShowAnalysisScript/v2 --cli-profile=profileName --project_id=value --analysis_script_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  script_id
    string    UUID
  project_id
    string    Project ID.
  workspace_id
    string    Workspace ID.
  script_name
    string    Script name.
  category
    string    **Definition**
    Script category.
    - **RETRIEVE**: retrieval
    - **ANALYSIS**: analysis
    
    **Constraints**
    N/A
    **Range**
    - RETRIEVE
    - ANALYSIS
    
    **Default Value**
    N/A
  directory
    string    Script directory group name. Length: 1 to 256 characters.
  description
    string    Script description. Length: 1 to 1,024 characters.
  script_type
    string    **Definition**
    Analysis script type.
    - **SEC_MASTER_SQL** SecMaster SQL statements
    - **RETRIEVE_SQL**: retrieval SQL statements
    
    **Constraints**
    N/A
    **Range**
    - SEC_MASTER_SQL
    - RETRIEVE_SQL
    
    **Default Value**
    N/A
  retrieve_table_id
    string    UUID
  script
    string    Script content. Length: 1 to 10,240 characters.
  owner
    string    IAM user ID.
  script_params.[N].key
    string    Key.
  script_params.[N].value
    string    Value.
  create_by
    string    IAM user ID.
  create_time
    integer    Timestamp, in ms.
  update_by
    string    IAM user ID.
  update_time
    integer    Timestamp, in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "category": "ANALYSIS",
  "create_by": "97a32a8e599744d894c47c6fde4a239c",
  "create_time": 1768202763261,
  "description": "faasdf",
  "directory": "test2",
  "owner": "faf",
  "project_id": "c796dfc5f1644915ae072b7642a2cd93",
  "script": "select * from i_sec_hss_vul limit 1",
  "script_id": "b41eb543-25b6-4f78-8907-64b73b93c463",
  "script_name": "sousuososu",
  "script_type": "SEC_MASTER_SQL",
  "update_by": "test_user",
  "update_time": 1768295636672,
  "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
