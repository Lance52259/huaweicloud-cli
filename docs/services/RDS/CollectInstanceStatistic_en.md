# CollectInstanceStatistic

Instance statistics on the overview page

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/statistic`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language. The default value is en-us.
  --engine
    optional    string    query    Engine type
```

## Examples

```bash
hcloud RDS CollectInstanceStatistic --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  abnormal_num
    integer    Number of abnormal instances
  disk_full_num
    integer    Number of instances with insufficient disk space
  frozen_num
    integer    Number of frozen instances
  normal_num
    integer    Number of running instances
  total_num
    integer    Total number of instances
  wait_reboot_num
    integer    Number of instances waiting for restart
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "abnormal_num": 0,
  "disk_full_num": 0,
  "frozen_num": 0,
  "normal_num": 0,
  "total_num": 0,
  "wait_reboot_num": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
