# ListDirectories

This API is used to query the directory group.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/directories`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --category
    required    string    query    **Definition**
    Directory type.
    - **TABLE**: table
    - **PIPE**: pipeline
    - **RETRIEVE_SCRIPT**: retrieval script
    - **ANALYSIS_SCRIPT**: analysis script
    - **DATA_TRANSFORMATION**: data processing
    - **ALERT_RULE**: alert rule
    
    **Constraints**
    N/A
    **Range**
    - TABLE
    - PIPE
    - RETRIEVE_SCRIPT
    - ANALYSIS_SCRIPT
    - DATA_TRANSFORMATION
    - ALERT_RULE
    
    **Default Value**
    N/A
```

## Examples

```bash
hcloud SecMaster ListDirectories/v2 --cli-profile=profileName --project_id=value --workspace_id=value --category=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  project_id
    string    Project ID.
  workspace_id
    string    Workspace ID.
  directories.[N]
    array<string>    Directory group.
  directory_i18ns.[N].directory
    string    Directory group.
  directory_i18ns.[N].directory_en
    string    Directory group.
  directory_i18ns.[N].directory_fr
    string    Directory group.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "directories": [
    "1"
  ],
  "directory_i18ns": [
    {
      "directory": "1",
      "directory_en": "1",
      "directory_fr": "1"
    }
  ],
  "project_id": "c796dfc5f1644915ae072b7642a2cd93",
  "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
