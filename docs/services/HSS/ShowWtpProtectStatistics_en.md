# ShowWtpProtectStatistics

This API is used to gather protection data statistics, including the numbers of protected servers, directories, and tampering attacks defended in the last seven days.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/wtp/statistics`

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
hcloud HSS ShowWtpProtectStatistics --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  protect_host_num
    integer    **Definition**
    Total number of protected servers, including servers in the **Protected**, **Partially protected**, **Protection suspended**, **Protection failed**, **Protection interrupted**, and **Enabling** states.
    **Range**
    The minimum value is 0 and the maximum value is 1,000,000.
  protect_success_host_num
    integer    **Definition**
    Total number of servers in the protected state
    **Range**
    Minimum value: 0; maximum value: 1000000
  protect_fail_host_num
    integer    **Definition**
    Total number of servers where protection failed
    **Range**
    Minimum value: 0; maximum value: 1000000
  anti_tampering_num
    integer    **Definition**
    Events in the last 168 hours
    **Range**
    Minimum value: 0; maximum value: 50,000,000
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "anti_tampering_num": 313,
  "protect_fail_host_num": 1,
  "protect_host_num": 6,
  "protect_success_host_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
