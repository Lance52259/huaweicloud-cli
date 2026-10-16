# ListAgentVersion

This API is used to query the agent version list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/setting/agent-version`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --os_type
    optional    string    query    **Definition**
    OS type.
    **Constraints**
    N/A
    **Range**
    - **Linux**
    - **Windows**
    
    **Default Value**
    None
```

## Examples

```bash
hcloud HSS ListAgentVersion --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].os_type
    string    OS type. Its value can be:
      - Linux
      - Windows
  data_list.[N].latest_version
    string    Latest version number
  data_list.[N].version_list.[N].release_version
    string    Version
  data_list.[N].version_list.[N].release_note
    string    Version Description
  data_list.[N].version_list.[N].update_time
    integer    Update time, in milliseconds
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "latest_version": "xxx",
      "os_type": "Linux",
      "version_list": [
        {
          "release_note": "xx",
          "release_version": "xxx",
          "update_time": 1717526400000
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
