# ListPostgresqlHbaInfoHistory

Queries the modification history of the pg_hba.conf file of an instance

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/hba-info/history`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    instance_id
  --end_time
    optional    string    query    End time. If this parameter is not transferred, the current time (UTC time zone) is used by default.
  --start_time
    optional    string    query    Start time. The default value is 00:00 on the current day (UTC time zone).
```

## Examples

```bash
hcloud RDS ListPostgresqlHbaInfoHistory --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "after_confs": [
      {
        "address": "0.0.0.0/0",
        "database": "all",
        "mask": "",
        "method": "md5",
        "priority": 0,
        "type": "hostssl",
        "user": "all"
      }
    ],
    "before_confs": [
      {
        "address": "0.0.0.0/0",
        "database": "all",
        "mask": "",
        "method": "md5",
        "priority": 0,
        "type": "host",
        "user": "all"
      }
    ],
    "fail_reason": "",
    "status": "successs",
    "time": "2023-08-01 09:00:00"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
