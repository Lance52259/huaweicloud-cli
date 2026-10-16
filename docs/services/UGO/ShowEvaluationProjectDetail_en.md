# ShowEvaluationProjectDetail

This API is used to query details about an evaluation project.

- Service: UGO (UGO)
- API Version: v1
- Request: `GET /v1/{{project_id}}/evaluation-projects/{{evaluation_project_id}}/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --evaluation_project_id
    required    string    path    Evaluation project ID.
```

## Examples

```bash
hcloud UGO ShowEvaluationProjectDetail --cli-profile=profileName --project_id=value --evaluation_project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  source_db_size
    string    Database size.
  source_db_schema
    integer    Number of schemas in the database.
  source_db_cpu
    string    Number of vCPUs of the database.
  source_db_character_set
    string    Character set.
  source_db_os
    string    Database OS.
  source_db_instance_num
    integer    Number of instances.
  source_db_ram
    string    Memory of the database.
  source_db_info.user_name
    string    User name.
  source_db_info.connection_string
    string    Connection string
  source_db_info.source_db_type
    string    Source database type.
  source_db_info.service_name
    string    Service name.
  source_db_info.ip
    string    ip.
  source_db_info.port
    string    port.
  source_db_phy_ram
    string    Physical RAM of the database.
  source_db_version
    string    Database version.
  source_db_conf
    string    Database configurations.
  source_db_clock
    string    Time zone of the database.
  evaluation_project_id
    integer    Evaluation project ID.
  evaluation_project_name
    string    Evaluation project name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "evaluation_project_id": 230,
  "evaluation_project_name": "best_UGO",
  "source_db_character_set": "ZHS16GBK",
  "source_db_clock": "+00:00",
  "source_db_conf": "Single Instance",
  "source_db_cpu": "2",
  "source_db_info": {
    "connection_string": "100.xx.xxx.xxx:1521:ORCL",
    "ip": null,
    "port": "null",
    "service_name": "orcl",
    "source_db_type": "ORACLE",
    "user_name": "ugo"
  },
  "source_db_instance_num": 1,
  "source_db_os": "Linux x86 64-bit",
  "source_db_phy_ram": "7.62 GB",
  "source_db_ram": "SGA 0.99 GB, PGA 0.2 GB, AMM",
  "source_db_schema": 39,
  "source_db_size": "0.094 TB",
  "source_db_version": "11.2.0.1.0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
