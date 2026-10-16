# ShowRaspProtectStatistics

This API is used to collect protection data statistics, including the number of added protected servers and the number of microservice attacks blocked by RASP in the last seven days.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/rasp/statistics`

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
hcloud HSS ShowRaspProtectStatistics --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  protect_host_num
    integer    **Definition**
    Total number of cloud servers that have been added for application protection in the current project (or specified enterprise project). The statistics are collected from all the servers where RASP protection has been enabled.
    **Range**
    The value range is 0 to the total number of cloud servers in the project (no upper limit, subject to the account resource quota).
  anti_tampering_num
    integer    **Definition**
    Total number of tampering attacks that are successfully blocked by RASP in the current project (or specified enterprise project) in the last seven days, corresponding to the number of microservice RASP attacks in the last seven days in the function description.
    **Range**
    The value range starts from 0. It has no fixed upper limit. (The upper limit is subject to the attack frequency.)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "anti_tampering_num": 0,
  "protect_host_num": 9
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
