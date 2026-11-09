# UploadSpecialConfigurationSetting

This API is used to configure advanced migration options for a task, for example, specifying the files or paths to be synchronized.

- Service: SMS (SMS)
- API Version: v3
- Request: `POST /v3/tasks/{{task_id}}/configuration-setting`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --task_id
    required    string    path    Task ID.
  --configurations.[N].config_key
    required    string    body    The advanced migration options to be configured.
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
  --configurations.[N].config_value
    required    string    body    The value specified for the advanced migration option. It is stored in the database and parsed on the Agent.
  --configurations.[N].config_status
    optional    string    body    The reserved field that describes the configuration status.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMS UploadSpecialConfigurationSetting --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMS UploadSpecialConfigurationSetting --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "configurations": [
      {
        "config_key": "MIGRATE_EXCLUDE_DIR",
        "config_status": "string",
        "config_value": "string"
      }
    ]
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMS UploadSpecialConfigurationSetting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    Advanced migration options were configured successfully.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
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
