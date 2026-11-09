# StartPlugin

This API is used to start a plugin.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/plugins/attachments/start`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --plugin_code
    required    string    body    **Definition**
    Plug-in ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --host_id_list.[N]
    optional    array<string>    body    **Definition**
    Server ID list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --operate_all
    optional    boolean    body    **Definition**
    Whether an operation is performed on all objects. The priority of this parameter is higher than that of **host_id_list**. If this parameter is set to **true**, the operation will still be performed on all objects even if **host_id_list** is not empty.
    **Constraints**
    N/A
    **Range**
    - **true**: Start or stop all the plug-ins that meet specified conditions.
    - **false**: The plug-in is started or stopped only on the servers specified in **host_id_list**.
    **Default Value**
    false
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS StartPlugin --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS StartPlugin --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "host_id_list": [
      {}
    ],
    "operate_all": true,
    "plugin_code": "string"
  },
  "path": {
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
hcloud HSS StartPlugin --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
