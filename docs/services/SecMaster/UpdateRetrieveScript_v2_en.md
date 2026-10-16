# UpdateRetrieveScript

This API is used to update retrieval script.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/retrieve-scripts/{{retrieve_script_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --retrieve_script_id
    required    string    path    Retrieval script ID.
  --workspace_id
    required    string    path    Workspace ID.
  --description
    optional    string    body    Script description. Length: 1 to 1,024 characters.
  --directory
    optional    string    body    Script directory group name. Length: 1 to 256 characters.
  --script
    optional    string    body    Script content. Length: 1 to 10,240 characters.
  --script_name
    optional    string    body    Script name.
```

## Examples

1. Run `hcloud SecMaster UpdateRetrieveScript/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateRetrieveScript/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "directory": "value",
    "script": "value",
    "script_name": "value"
  },
  "path": {
    "project_id": "value",
    "retrieve_script_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdateRetrieveScript/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  table_id
    string    UUID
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
  script
    string    Script content. Length: 1 to 10,240 characters.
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
  "category": "RETRIEVE",
  "create_by": "test_user",
  "create_time": 1768463068520,
  "description": "",
  "directory": "",
  "project_id": "c796dfc5f1644915ae072b7642a2cd93",
  "script": "limit 1",
  "script_id": "1477cf32-07c1-43c1-a925-ebd758c0765e",
  "script_name": "test11",
  "table_id": "bab66a37-7d79-463f-9140-cbd47448d384",
  "update_by": "test_user",
  "update_time": 1768463068520,
  "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
