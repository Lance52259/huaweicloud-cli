# ListErrorServers

This API is used to query the list of source servers that failed to be migrated and the reported error messages.

- Service: SMS (SMS)
- API Version: v3
- Request: `GET /v3/errors`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --offset
    required    integer    query    The offset.
  --enterprise_project_id
    optional    string    query    The ID of the enterprise project to be queried.
  --limit
    optional    integer    query    The number of failed source servers recorded on each page.
```

## Examples

```bash
hcloud SMS ListErrorServers --cli-profile=profileName --offset=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    The number of source servers that failed to be migrated due to errors.
  migration_errors.[N].error_json
    string    The error message in JSON format.
  migration_errors.[N].host_name
    string    The hostname of the source server, which is obtained from the user system and may be empty.
  migration_errors.[N].name
    string    The source server name in SMS.
  migration_errors.[N].source_id
    string    The source server ID.
  migration_errors.[N].source_ip
    string    The IP address of the source server.
  migration_errors.[N].target_ip
    string    The IP address of the target server.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 4,
  "migration_errors": [
    {
      "error_json": "{\"error_code\":\"SMS.1302\",\"error_param\":\"[\\\"/\\\", \\\"/mnt/vdb1\\\"]\"}",
      "host_name": null,
      "name": "sms-ubuntu",
      "source_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "source_ip": "192.168.0.235",
      "target_ip": null
    },
    {
      "error_json": "{\"error_param\":\"[\\\"192.168.0.1\\\"]\",\"error_code\":\"SMS.2802\"}",
      "host_name": "sms-win08",
      "name": "sms-win08",
      "source_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "source_ip": "192.168.0.163",
      "target_ip": null
    },
    {
      "error_json": "{\"error_code\":\"SMS.1114\",\"error_param\":\"[]\"}",
      "host_name": "sms-win16",
      "name": "sms-win16",
      "source_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "source_ip": "192.168.0.154",
      "target_ip": null
    },
    {
      "error_json": "{\"error_code\":\"SMS.3805\",\"error_param\":\"[]\"}",
      "host_name": null,
      "name": "sms-centos",
      "source_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "source_ip": "192.168.77.77",
      "target_ip": null
    }
  ]
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
