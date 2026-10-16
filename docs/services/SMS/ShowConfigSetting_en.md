# ShowConfigSetting

This API is used to query the settings of advanced migration options of a task.

- Service: SMS (SMS)
- API Version: v3
- Request: `GET /v3/tasks/{{task_id}}/configuration-setting`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --task_id
    required    string    path    Task ID.
  --config_key
    optional    string    query    The advanced migration options to be queried.
```

## Examples

```bash
hcloud SMS ShowConfigSetting --cli-profile=profileName --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    The task ID.
  migrate_type
    string    The migration method.
    WINDOWS_MIGRATE_BLOCK
    LINUX_MIGRATE_FILE
    LINUX_MIGRATE_BLOCK
  configurations.[N].config_key
    string    The advanced migration options to be configured.
    **MIGRATE_EXCLUDE_DIR**: indicates the directories to be excluded from the migration.
    **SYNC_EXCLUDE_DIR**: indicates the directories to be excluded from the synchronization.
    **ONLY_SYNC_DIR**: indicates the directories to be included in the synchronization.
    **CONSISTENCY_DIR**: indicates the directories for consistency verification.
    **CONSISTENCY_DIR_ILLEGAL**: indicates illegal directories found after consistency verification.
    **LINUX_BLOCK_COMPRESS_THREAD_NUM**: indicates the number of compression threads for Linux block-level migration.
    **MIGRATE_DST_IP**: indicates the target IP address used for the migration.
    **LINUX_BLOCK_CACHE_SIZE**: indicates the cache size for Linux block-level migration.
    **LINUX_CPU_LIMIT**: indicates the CPU limit for Linux migration.
    **LINUX_MEM_LIMIT**: indicates the memory limit for Linux migration.
    **LINUX_IO_LIMIT**: indicates the I/O limit for Linux migration.
    **NUM_PROCESS_MIGRATE**: indicates the number of migration processes.
    **NUM_PROCESS_SYNC**: indicates the number of synchronization processes.
    **CONSISTENCY_RECHECK**: indicates the re-verification of inconsistencies found.
    **CONSISTENCY_MODE**: indicates the consistency verification mode.
    **DYNAMIC_PORT**: indicates a dynamic port.
    **INSTALL_PWD_AGENT**: indicates whether to install the password reset plug-in. The value **true** indicates that the plug-in will be installed. The default value is **true**.
  configurations.[N].config_value
    string    The value specified for the advanced migration option. It is stored in the database and parsed on the Agent.
  configurations.[N].config_status
    string    The reserved field that describes the configuration status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configurations": [
    {
      "config_key": "MIGRATE_EXCLUDE_PATH",
      "config_status": "",
      "config_value": "/test"
    }
  ],
  "migrate_type": "LINUX_FILE_MIGRATE",
  "task_id": "0867ef5f3xxxxxxxxxxxxxxx"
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
