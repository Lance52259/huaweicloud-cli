# ShowVulStatics

This API is used to query vulnerability management statistics.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/statistics`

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
hcloud HSS ShowVulStatics --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  need_urgent_repair
    integer    **Definition**
    Number of vulnerabilities that need to be fixed urgently
    **Range**
    The value range is 0 to 2,147,483,647.
  unrepair
    integer    **Definition**
    Number of vulnerabilities not fixed
    **Range**
    The value range is 0 to 2,147,483,647.
  existed_vul_hosts
    integer    **Definition**
    Number of servers with vulnerabilities
    **Range**
    The value range is 0 to 2,147,483,647.
  today_handle
    integer    **Definition**
    Vulnerabilities handled today
    **Range**
    The value range is 0 to 2,147,483,647.
  all_handle
    integer    **Definition**
    Total handled vulnerabilities
    **Range**
    The value range is 0 to 2,147,483,647.
  supported
    integer    **Definition**
    Supported vulnerabilities
    **Range**
    The value range is 0 to 2,147,483,647.
  vul_library_update_time
    integer    **Definition**
    Vulnerability database update time (timestamp, in milliseconds)
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "all_handle": 44,
  "existed_vul_hosts": 33,
  "need_urgent_repair": 22,
  "supported": 78,
  "today_handle": 77,
  "unrepair": 23,
  "vul_library_update_time": 1692170925188
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
