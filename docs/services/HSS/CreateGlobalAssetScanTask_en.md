# CreateGlobalAssetScanTask

This API is used to create a global asset scan task.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/asset/assign-task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --category
    required    string    query    **Definition**
    Asset Type
    **Constraints**
    N/A
    **Range**
    - **host**: server asset
    - **container**: container asset
    **Default Value**
    host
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
  --all_hosts
    optional    boolean    body    **Definition**
    Delivers the scan of all servers.
    **Constraints**
    N/A
    **Range**
    - true: All servers are scanned.
    - false: Do not scan all servers.
    **Default Value**
    N/A
  --host_ids.[N]
    optional    array<string>    body    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
    **Default Value**
    N/A
  --server_group.[N]
    optional    array<string>    body    **Definition**
    Server group ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS CreateGlobalAssetScanTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS CreateGlobalAssetScanTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "all_hosts": "false",
    "host_ids": [
      {}
    ],
    "server_group": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS CreateGlobalAssetScanTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error
    string    **Definition**
    Failure cause.
    **Range**
    The value can contain 1 to 256 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": "84b5266c14ae489fa6549827f032dc62-all_granted_eps processed 1 tasks successfully."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
