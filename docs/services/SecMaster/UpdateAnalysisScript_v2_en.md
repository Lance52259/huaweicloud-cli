# UpdateAnalysisScript

This API is used to update an analysis script.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/analysis-scripts/{{analysis_script_id}}`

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
  --script
    required    string    body    Script content. Length: 1 to 10,240 characters.
  --script_name
    required    string    body    Script name.
  --script_type
    required    string    body    **Definition**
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
  --description
    optional    string    body    Script description. Length: 1 to 1,024 characters.
  --directory
    optional    string    body    Script directory group name. Length: 1 to 256 characters.
  --owner.[N].key
    optional    string    body    Key.
  --owner.[N].value
    optional    string    body    Value.
  --retrieve_table_id
    optional    string    body    UUID
  --script_params.[N].key
    optional    string    body    Key.
  --script_params.[N].value
    optional    string    body    Value.
```

## Examples

1. Run `hcloud SecMaster UpdateAnalysisScript/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateAnalysisScript/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "directory": "value",
    "owner": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "retrieve_table_id": "value",
    "script": "value",
    "script_name": "value",
    "script_params": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "script_type": "value"
  },
  "path": {
    "analysis_script_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdateAnalysisScript/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  "create_by": "c5dc81eef620481bb2f233fdcbd59868",
  "create_time": 1767943583486,
  "description": "",
  "directory": "",
  "owner": "",
  "project_id": "f69081793d9e4ea8a2f479dcef961989",
  "script": "SELECT\n  sm_lookup_ti ('ip', '0.0.0.0') as sysext\nfrom\n  security_alert",
  "script_id": "9bb44d76-f9ac-429d-8570-0c4df22d8960",
  "script_name": "test_script",
  "script_type": "SEC_MASTER_SQL",
  "update_by": "c5dc81eef620481bb2f233fdcbd59868",
  "update_time": 1767943629246,
  "workspace_id": "f44065f5-557b-4376-ae02-8c65ef1960f4"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
