# ListAgentInstallScript

This API is used to query the agent installation script.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/setting/agent-install-script`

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
  --os_arch
    required    string    query    System architecture: x86_64 or aarch64. If os_type is set to Windows, only x86_64 can be selected.
  --os_type
    required    string    query    OS type: Windows and Linux
  --batch_install
    optional    boolean    query    Whether to install in batches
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
  --outside_group_id
    optional    string    query    Server group ID. This parameter has been discarded.
  --outside_host
    optional    boolean    query    Huawei Cloud scenario or not
  --type
    optional    string    query    Type: password and ssh_key
```

## Examples

1. Run `hcloud HSS ListAgentInstallScript --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAgentInstallScript --skeleton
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
    "os_arch": "value",
    "os_type": "value",
    "outside_group_id": "value",
    "outside_host": true,
    "type": "value"
  }
}
```

```bash
hcloud HSS ListAgentInstallScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  install_script_list.[N].package_type
    string    Package type
  install_script_list.[N].cmd
    string    Command
  install_script_list.[N].package_download_url
    string    Package download URL
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "install_script_list": [
    {
      "cmd": "curl -k -O xxxxxxagent_Install.sh",
      "package_type": "Linux"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
