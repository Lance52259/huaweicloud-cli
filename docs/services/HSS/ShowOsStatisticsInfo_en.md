# ShowOsStatisticsInfo

Asset Management - Overview - Asset Status - OS Statistics

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/asset/overview/status/os`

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
```

## Examples

```bash
hcloud HSS ShowOsStatisticsInfo --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  win_num
    integer    win_num
  linux_num
    integer    linux_num
  os_list.[N].os_name
    string    os_name
  os_list.[N].os_type
    string    os_type
  os_list.[N].number
    integer    os_number
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "linux_num": 43,
  "os_list": [
    {
      "number": 5,
      "os_name": "CentOS",
      "os_type": "Linux"
    },
    {
      "number": 1,
      "os_name": "Debian",
      "os_type": "Linux"
    },
    {
      "number": 17,
      "os_name": "EulerOS",
      "os_type": "Linux"
    },
    {
      "number": 15,
      "os_name": "HCE",
      "os_type": "Linux"
    },
    {
      "number": 1,
      "os_name": "HCE OS",
      "os_type": "Linux"
    },
    {
      "number": 3,
      "os_name": "Kylin Linux Advanced Server",
      "os_type": "Linux"
    },
    {
      "number": 1,
      "os_name": "Ubuntu",
      "os_type": "Linux"
    },
    {
      "number": 4,
      "os_name": "Windows 10",
      "os_type": "Windows"
    },
    {
      "number": 3,
      "os_name": "Windows Server 2012 R2",
      "os_type": "Windows"
    },
    {
      "number": 8,
      "os_name": "Windows Server 2016",
      "os_type": "Windows"
    }
  ],
  "win_num": 15
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
