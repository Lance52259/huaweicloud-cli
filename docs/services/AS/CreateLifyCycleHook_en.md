# CreateLifyCycleHook

This interface is used to create a lifecycle hook for an AS group. Up to five lifecycle hooks can be created for one AS group.After the creation, when the AS group performs a scaling action, the lifecycle hook suspends the target instance and sets it to be in Wait (Adding to AS group) or Wait (Removing from AS group) status. This status retains until the timeout duration expires or you manually call back this status.During the instance waiting duration, you can perform customized operations. For example, you can install or configure software on a newly started instance, or download the log file from the instance before the instance terminates.

- Service: AS (AS)
- API Version: v1
- Request: `POST /autoscaling-api/v1/{{project_id}}/scaling_lifecycle_hook/{{scaling_group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Specifies the AS group ID.
  --lifecycle_hook_name
    required    string    body    Specifies the lifecycle hook name. The name contains only letters, digits, underscores (_), and hyphens (-), and cannot exceed 32 characters.
  --lifecycle_hook_type
    required    string    body    Specifies the lifecycle hook type. Options:INSTANCE_TERMINATING: The hook suspends the instance when the instance is terminated.INSTANCE_LAUNCHING: The hook suspends the instance when the instance is started.
  --notification_topic_urn
    required    string    body    Specifies a unique topic in SMN.This parameter specifies a notification object for a lifecycle hook. When an instance is suspended by the lifecycle hook, the SMN service sends a notification to the object. This notification contains the basic instance information, your customized notification content, and the token for controlling lifecycle operations.
  --default_result
    optional    string    body    Specifies the default lifecycle hook callback operation. By default, this operation is performed when the timeout duration expires.ABANDONCONTINUENOTE:If an instance is starting, CONTINUE indicates that your customized operations are successful and the instance can be used. ABANDON indicates that your customized operations failed, and the instance will be terminated. In such a case, the scaling action fails, and you must create a new instance.If an instance is stopping, both ABANDON and CONTINUE allow instance termination. The difference between the two states is as follows: ABANDON stops other lifecycle hooks, but CONTINUE allows the completion of other lifecycle hooks.The default value of this parameter is ABANDON.
  --default_timeout
    optional    integer    body    Specifies the lifecycle hook timeout duration, which ranges from 60 to 86400 in the unit of second. The default value is 3600.By default, this parameter specifies the instance waiting duration. You can prolong the timeout duration or perform the CONTINUE or ABANDON operation before the timeout duration expires.
  --notification_metadata
    optional    string    body    Specifies a customized notification, which contains no more than 256 characters in length. The message cannot contain the following characters: <>&'()After a notification object is configured, the SMN service sends your customized notification to the object.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AS CreateLifyCycleHook --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS CreateLifyCycleHook --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "default_result": "ABANDON",
    "default_timeout": 0,
    "lifecycle_hook_name": "string",
    "lifecycle_hook_type": "INSTANCE_TERMINATING",
    "notification_metadata": "string",
    "notification_topic_urn": "string"
  },
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AS CreateLifyCycleHook --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  lifecycle_hook_name
    string    Specifies the lifecycle hook name.
  lifecycle_hook_type
    string    Specifies the lifecycle hook type.
    
    INSTANCE_TERMINATING
    INSTANCE_LAUNCHING
  default_result
    string    Specifies the default lifecycle hook callback operation.
    
    ABANDON
    CONTINUE
  default_timeout
    integer    Specifies the lifecycle hook timeout duration in the unit of second.
  notification_topic_urn
    string    Specifies a unique topic in SMN.
  notification_topic_name
    string    Specifies the topic name in SMN.
  notification_metadata
    string    Specifies the notification message.
  create_time
    string    Specifies the UTC-compliant time when the lifecycle hook is created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2019-03-18T16:00:11Z",
  "default_result": "ABANDON",
  "default_timeout": 3600,
  "lifecycle_hook_name": "test-hook1",
  "lifecycle_hook_type": "INSTANCE_LAUNCHING",
  "notification_topic_name": "gsh",
  "notification_topic_urn": "urn:smn:regionId:b53e5554fad0494d96206fb84296510b:gsh"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
