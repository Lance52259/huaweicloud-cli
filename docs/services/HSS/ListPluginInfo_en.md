# ListPluginInfo

This API is used to retrieve plugin details.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/plugins/code/{{code}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --code
    required    string    path    **Definition**
    Plug-in ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --agent_version
    optional    string    query    **Definition**
    Agent version.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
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
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --plugin_arch
    optional    string    query    **Definition**
    Plug-in architecture.
    **Constraints**
    N/A
    **Range**
    - **x86_64**: x86 architecture
    - **arm**: Arm architecture
    
    **Default Value**
    N/A
  --plugin_os_type
    optional    string    query    **Definition**
    OS type supported by the plug-in.
    **Constraints**
    N/A
    **Range**
    - Linux
    - Windows
    
    **Default Value**
    N/A  |
  --plugin_version
    optional    string    query    **Definition**
    Plug-in version.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListPluginInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListPluginInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "code": "value",
    "project_id": "value"
  },
  "query": {
    "agent_version": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "plugin_arch": "value",
    "plugin_os_type": "value",
    "plugin_version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListPluginInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].name
    string    **Definition**
    Plug-in name.
    **Range**
    N/A
  data_list.[N].id
    string    **Definition**
    Plug-in ID.
    **Range**
    N/A
  data_list.[N].version
    string    **Definition**
    Plug-in version.
    **Range**
    N/A
  data_list.[N].agent_version
    string    **Definition**
    Earliest agent version supported by the plug-in.
    **Range**
    N/A
  data_list.[N].arch
    string    **Definition**
    Plug-in architecture.
    **Range**
    - **x86_64**: x86 architecture
    - **arm**: Arm architecture
  data_list.[N].os_type
    string    **Definition**
    OS type supported by the plug-in.
    **Range**
    - Linux
    - Windows
  data_list.[N].version_description
    string    **Definition**
    Plug-in version description.
    **Range**
    N/A
  data_list.[N].size
    string    **Definition**
    Plug-in installation package size (MB).
    **Range**
    N/A
  data_list.[N].cpu_limit
    integer    **Definition**
    Single-core CPU required for running the plug-in (0-100%).
    **Range**
    N/A
  data_list.[N].memory_limit
    integer    **Definition**
    Memory required for running the plug-in (MB).
    **Range**
    N/A
  data_list.[N].update_time
    integer    **Definition**
    Plug-in update time.
    **Range**
    N/A
  total_num
    integer    **Definition**
    Total number.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "agent_version": "1.0.0",
      "arch": "x86_64",
      "cpu_limit": 5,
      "id": "cf1a93c1-4565-4187-9c99-xxxx",
      "memory_limit": 50,
      "name": "NDR traffic check.",
      "os_type": "Linux",
      "size": "49.02",
      "update_time": 1758697255744,
      "version": "1.0.0"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
