# BatchSetSmn

This API is used to set exception notifications in batches. This parameter cannot be set for stopped tasks.
- You can select an existing SMN topic or manually enter a mobile number or email address.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/batch-set-smn`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N].engine_type
    required    string    body    Engine type.
  --jobs.[N].job_id
    required    string    body    Task ID.
  --jobs.[N].status
    required    string    body    Task status.
    **CREATING**: The task is being created. **CREATE_FAILED**: The task creation failed. **CONFIGURATION**: The task is being configured. **STARTJOBING**: The task is being started. **WAITING_FOR_START**: The task is waiting for starting. **START_JOB_FAILED**: The task failed to be started. **PAUSING**: The task is paused. **FULL_TRANSFER_STARTED**: Full migration or synchronization starts. Task initialization is in progress in the DR scenario. **FULL_TRANSFER_FAILED**: Full migration or synchronization failed. Task initialization failed in the DR scenario. **FULL_TRANSFER_COMPLETE**: Full migration or synchronization is complete. Task initialization is complete in the DR scenario. **INCRE_TRANSFER_STARTED**: Incremental migration or synchronization starts. Disaster recovery is in progress in the DR scenario. **INCRE_TRANSFER_FAILED**: Incremental migration or synchronization failed. An exception occurs in the DR scenario. **RELEASE_RESOURCE_STARTED**: The task is being stopped. **RELEASE_RESOURCE_FAILED**: The task failed to be stopped. **RELEASE_RESOURCE_COMPLETE**: The task is stopped. **REBUILD_NODE_STARTED**: The task is being recovered. **REBUILD_NODE_FAILED**: The task failed to be recovered. **CHANGE_JOB_STARTED**: The task is being changed. **CHANGE_JOB_FAILED**: The task failed to be changed. **DELETED**: The task is deleted. **CHILD_TRANSFER_STARTING**: The subtask is being started. **CHILD_TRANSFER_STARTED**: The subtask is being migrated. **CHILD_TRANSFER_COMPLETE**: The subtask migration is complete. **CHILD_TRANSFER_FAILED**: The subtask failed to be migrated. **RELEASE_CHILD_TRANSFER_STARTED**: The subtask is being stopped. **RELEASE_CHILD_TRANSFER_COMPLETE**: The subtask is stopped. **NODE_UPGRADE_START**: The upgrade starts. **NODE_UPGRADE_COMPLETE**: The upgrade is complete. **NODE_UPGRADE_FAILED**: The upgrade failed.
  --alarm_notify_info.alarm_to_user
    optional    boolean    body    Whether to notify users of abnormal alarms. If this parameter is not specified, the default value is false.
  --alarm_notify_info.delay_time
    optional    integer    body    Subscription delay.
  --alarm_notify_info.rpo_delay
    optional    integer    body    RPO delay.
  --alarm_notify_info.rto_delay
    optional    integer    body    RTO delay.
  --alarm_notify_info.subscriptions.[N].endpoints.[N]
    optional    array<string>    body    SMS or email list.
  --alarm_notify_info.subscriptions.[N].protocol
    optional    string    body    Notification methods.sms: SMS; email: email.
  --alarm_notify_info.topic_urn
    optional    string    body    Topic resource ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchSetSmn/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchSetSmn/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_notify_info": {
      "alarm_to_user": true,
      "delay_time": 0,
      "rpo_delay": 0,
      "rto_delay": 0,
      "subscriptions": [
        {
          "endpoints": [
            {}
          ],
          "protocol": "sms"
        }
      ],
      "topic_urn": "string"
    },
    "jobs": [
      {
        "engine_type": "string",
        "job_id": "string",
        "status": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS BatchSetSmn/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].id
    string    Task ID.
  results.[N].status
    string    Status.
    Values: **success** and **failed**
  results.[N].error_code
    string    Error code.
  results.[N].error_msg
    string    Error message.
  count
    integer    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "results": [
    {
      "id": "ed3723ca-d34a-42b0-9829-0baef12jb20b",
      "status": "success"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
