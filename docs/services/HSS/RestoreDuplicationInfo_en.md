# RestoreDuplicationInfo

This API is used to restore data using a backup.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/ransomware/duplication/{{backup_id}}/restore`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --backup_id
    required    string    path    **Definition**
    Backup ID.
    **Constraints**
    N/A
    **Range**
    The string can contain 0 to 64 characters.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --mappings.[N].backup_id
    optional    string    body    **Definition**
    Volume backup ID, which can be obtained from the console or via the API for querying a specified backup.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --mappings.[N].volume_id
    optional    string    body    **Definition**
    ID of the disk to which data is restored.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --power_on
    optional    boolean    body    **Definition**
    Whether to start the device after the restoration. It is started by default.
    **Constraints**
    N/A
    **Range**
    - **true**
    - **false**
    **Default Value**
    true
  --server_id
    optional    string    body    **Definition**
    ID of the target VM to be restored.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud HSS RestoreDuplicationInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS RestoreDuplicationInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "mappings": [
      {
        "backup_id": "value",
        "volume_id": "value"
      }
    ],
    "power_on": true,
    "server_id": "value"
  },
  "path": {
    "backup_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS RestoreDuplicationInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
