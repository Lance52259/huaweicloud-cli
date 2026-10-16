# ListPluginInstallScript

This API is used to obtain the Docker plug-in installation script.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/setting/docker-plugin-install-script`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud HSS ListPluginInstallScript --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListPluginInstallScript --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud HSS ListPluginInstallScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
