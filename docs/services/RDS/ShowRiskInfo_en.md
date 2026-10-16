# ShowRiskInfo

Query risk version information of a specified instance

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/show-risk-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
```

## Examples

```bash
hcloud RDS ShowRiskInfo --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  risks
    array    Risk version information
  risks.engine_name
    string    Current engine
  risks.engine_version
    string    Current engine minor version
  risks.guidance
    string    Guidance link, empty if no risk
  risks.influence
    string    Upgrade impact, empty if no risk
  risks.instance_id
    string    Instance ID
  risks.level
    integer    Risk level, default is 1
  risks.service_impact_duration
    string    Service impact duration, empty if no risk
  risks.suggest
    string    Suggested upgrade reason, empty if no risk
  risks.upgrade_duration
    string    Upgrade duration, empty if no risk
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "risks": [
    {
      "engine_name": "postgresql",
      "engine_version": "1.0.21",
      "guidance": "https://support.huaweicloud.com/usermanual-rds/rds_pg_05_0003.html",
      "influence": "The upgrade will restart the instance, and the service may experience a brief interruption of up to 30 seconds. Please perform this operation during off-peak hours and ensure your application has an automatic reconnection mechanism.",
      "instance_id": "d697f4a676d64e68a323711e559b021din03",
      "level": 1,
      "service_impact_duration": "",
      "suggest": "The version may occasionally have XX issues. It is recommended to upgrade the minor version to the latest during off-peak hours. If you have questions about the above risks or version information, you can log in to the Huawei Cloud website and submit a service ticket for consultation.",
      "upgrade_duration": ""
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
