# ListPluginInstallScript

This API is used to obtain the Docker plug-in installation script.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/setting/docker-plugin-install-script`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --operate_type
    required    string    query    **Definition**
    Operation type.
    **Constraints**
    N/A
    **Range**
    - **install**: installation
    - **upgrade**: upgrade
    - **uninstall**: uninstallation
    **Default Value**
    install
  --plugin
    required    string    query    **Definition**
    Plug-in type.
    **Constraints**
    N/A
    **Range**
    - **opa-docker-authz**: Docker plug-in.
    **Default Value**
    opa-docker-authz
  --batch_install
    optional    boolean    query    **Definition**
    Whether to install in batches
    **Constraints**
    N/A
    **Range**
    
    - **true**: yes
    - **false**: no
    **Default Value**
    true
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
  --outside_host
    optional    boolean    query    **Definition**
    Whether a server is a non-Huawei Cloud server.
    **Constraints**
    N/A
    **Range**
    - **true**: yes
    - **false**: no
    **Default Value**
    false
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListPluginInstallScript --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListPluginInstallScript --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "batch_install": true,
    "enterprise_project_id": "value",
    "operate_type": "value",
    "outside_host": true,
    "plugin": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListPluginInstallScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].package_type
    string    **Definition**
    Installation Package Type
    **Range**
    Length: 0 to 128 characters
  data_list.[N].cmd
    string    **Definition**
    Command cmd
    **Range**
    Length: 1 to 256 characters
  data_list.[N].package_download_url
    string    **Definition**
    Package download address
    **Range**
    Length: 1 to 256 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cmd": "xxx",
      "package_download_url": "xxxx",
      "package_type": "xxx"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
