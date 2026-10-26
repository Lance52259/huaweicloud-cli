# SetProtectDirSwitchInfo

This API is used to suspend or resume protection for a directory.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/wtp/{{host_id}}/protect-directories/status`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    Server ID.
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
  --enable_protect
    required    boolean    body    **Definition**
    Whether to suspend or resume the protection of the protected directory.
    **Constraints**
    N/A
    **Range**
    - **true**: Enable protection.
    - **false**: Protection is suspended.
    
    **Default Value**
    false
  --protect_dir_list.[N]
    required    array<string>    body    Path of the protected directory.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS SetProtectDirSwitchInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS SetProtectDirSwitchInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enable_protect": true,
    "protect_dir_list": [
      {}
    ]
  },
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS SetProtectDirSwitchInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
