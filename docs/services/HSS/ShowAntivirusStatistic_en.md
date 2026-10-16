# ShowAntivirusStatistic

This API is used to query virus scan statistics.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/antivirus/statistic`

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
hcloud HSS ShowAntivirusStatistic --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_malware_num
    integer    **Definition**
    Total viruses
    **Range**
    The value range is 0 to 2,147,483,647.
  malware_host_num
    integer    **Definition**
    Number of affected servers.
    **Range**
    The value range is 0 to 2,147,483,647.
  total_task_num
    integer    **Definition**
    Total number of scan tasks.
    **Range**
    The value range is 0 to 2,147,483,647.
  scanning_task_num
    integer    **Definition**
    Number of running tasks.
    **Range**
    The value range is 0 to 2,147,483,647.
  latest_scan_time
    integer    **Definition**
    Attack
    **Range**
    The value ranges from 0 to 9223372036854775807. The time format is a timestamp (UTC time zone, starting from 1970-01-01 00:00:00), in milliseconds.
  scan_type
    string    **Definition**
    Job type
    **Range**
    Its value can be:
      - **quick**: quick scan
      - **full**: full disk scan
      - **custom**: custom scan
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "latest_scan_time": 1737533133178,
  "malware_host_num": 9,
  "scan_type": "quick",
  "scanning_task_num": 0,
  "total_malware_num": 118,
  "total_task_num": 130
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
