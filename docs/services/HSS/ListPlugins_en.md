# ListPlugins

This API is used to query the plugin list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/plugins`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --code
    optional    string    query    **Definition**
    Plug-in ID.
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
  --name
    optional    string    query    **Definition**
    Plug-in name.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListPlugins --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListPlugins --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "code": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListPlugins --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].code
    string    **Definition**
    Plug-in ID.
    **Range**
    N/A
  data_list.[N].name
    string    **Definition**
    Plug-in name.
    **Range**
    N/A
  data_list.[N].description
    string    **Definition**
    Plug-in description.
    **Range**
    N/A
  data_list.[N].tags.[N]
    array<string>    **Definition**
    Plug-in label information.
    **Range**
    N/A
  data_list.[N].installed_attachment_num
    integer    **Definition**
    Number of servers where the plug-in has been installed.
    **Range**
    N/A
  data_list.[N].uninstall_attachment_num
    integer    **Definition**
    Number of servers where the plug-in is not installed, including servers where the plug-in has not been installed, is being installed, or fails to be installed.
    **Range**
    N/A
  data_list.[N].max_cpu_limit
    integer    **Definition**
    Maximum single-core CPU (0-100%) required for running a plug-in in this type of plug-in package.
    **Range**
    N/A
  data_list.[N].max_memory_limit
    integer    **Definition**
    Maximum memory (MB) required for running a plug-in in this type of plug-in package.
    **Range**
    N/A
  data_list.[N].max_size
    string    **Definition**
    Maximum plug-in size (MB) in this type of plug-in package.
    **Range**
    N/A
  data_list.[N].display_mode
    integer    **Definition**
    Plug-in display mode.
    **Range**
    - **0**: All plug-in operations are supported.
    - **1**: Plug-ins cannot be installed or uninstalled.
    - **2**: No functions of the plug-in are supported.
  total_num
    integer    **Definition**
    Total number of plug-ins.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "code": "ndr_plugin_xxx",
      "description": "NDR traffic check plug-in.",
      "display_mode": 1,
      "installed_attachment_num": 1,
      "max_cpu_limit": 5,
      "max_memory_limit": 50,
      "max_size": "49.02",
      "name": "NDR traffic check.",
      "tags": [
        "Traffic Check"
      ],
      "uninstall_attachment_num": 1
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
