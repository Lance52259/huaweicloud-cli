# CreateRetrieveScript

This API is used to create a retrieval script.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/retrieve-scripts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --category
    required    string    body    **Definition**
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
  --script
    required    string    body    Script content. Length: 1 to 10,240 characters.
  --script_name
    required    string    body    Script name.
  --table_id
    required    string    body    UUID
  --description
    optional    string    body    Script description. Length: 1 to 1,024 characters.
  --directory
    optional    string    body    Script directory group name. Length: 1 to 256 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateRetrieveScript/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateRetrieveScript/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category": "ANALYSIS",
    "description": "test description",
    "directory": "Directory group.",
    "script": "select status, count(*) as count from table group by status",
    "script_name": "Script.",
    "table_id": "00000000-0000-0000-0000-000000000000"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateRetrieveScript/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  "create_time": 1768534520786,
  "description": "",
  "directory": "",
  "project_id": "c796dfc5f1644915ae072b7642a2cd93",
  "script": "limit 1",
  "script_id": "cf94b053-92fe-4678-a445-f227268cc6eb",
  "script_name": "test_log",
  "table_id": "f0679e6b-f065-4f21-a742-487797a50e7f",
  "update_by": "test_user",
  "update_time": 1768534520786,
  "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
