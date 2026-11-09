# UpdateInstance

This API is used to modify the information about a DCS instance, including the instance name, description, port, backup policy, start and end time of the maintenance window, and security group.

- Service: DCS (DCS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --description
    optional    string    body    Instance description.
     The description can contain a maximum of 1024 characters.
     > The backslash (\) and quotation mark (") are special characters for JSON messages. When using these characters in a parameter value, add the escape character (\) before the characters, for example, **\\** and **\"**.
  --instance_backup_policy.backup_type
    optional    string    body    Backup type.
     - **auto**: automatic backup
     - **manual**: manual backup
  --instance_backup_policy.periodical_backup_plan.backup_at.[N]
    optional    array<integer>    body    Day in a week on which backup starts. The value ranges from **1** to **7**, where **1** indicates Monday, and **7** indicates Sunday.
  --instance_backup_policy.periodical_backup_plan.begin_at
    optional    string    body    Time at which backup starts. **00:00-01:00** indicates that the backup starts at 00:00.
  --instance_backup_policy.periodical_backup_plan.period_type
    optional    string    body    Interval at which backup is performed, which supports only **weekly** currently.
  --instance_backup_policy.periodical_backup_plan.timezone_offset
    optional    string    body    Time zone in which backup is performed. Range: GMT –12:00 to GMT +12:00. If this parameter is left blank, the current time zone of the DCS-Server VM is used by default.
  --instance_backup_policy.save_days
    optional    integer    body    This parameter is mandatory when **backup_type** is set to **auto**.
     Retention period, in days. The value ranges from 1 to 7.
  --maintain_begin
    optional    string    body    UTC Time when the maintenance time window starts. The format is HH:mm:ss. '
     - The start time and end time of the maintenance time window must indicate the time segment of a supported maintenance time window. For details, see [Listing Maintenance Time Windows] (https://support.huaweicloud.com/en-us/api-dcs/ListMaintenanceWindows.html).
     - The start time must be set to 22:00:00, 02:00:00, 06:00:00, 10:00:00, 14:00:00, or 18:00:00.
     - The start time and end time must be set in pairs. If the start time is left blank, the end time must also be left blank.
  --maintain_end
    optional    string    body    UTC Time when the maintenance time window starts. The format is HH:mm:ss. '
     - The start time and end time of the maintenance time window must indicate the time segment of a supported maintenance time window. For details, see [Listing Maintenance Time Windows] (https://support.huaweicloud.com/en-us/api-dcs/ListMaintenanceWindows.html).
     - The end time is four hours later than the start time. For example, if the start time is 22:00:00, the end time is 02:00:00.
     - The start time and end time must be set in pairs. If the end time is left blank, the start time is also left blank.
  --name
    optional    string    body    Instance name.
    
     An instance name can contain letters, digits, underscores (_), and hyphens (-), and must start with a letter.
    
     When you create only one instance at a time, the value of this parameter can contain 4 to 64 characters. When you create multiple instances at a time, the value of this parameter can contain 4 to 56 characters. The instances are named in the format of *custom name*-*n*, where *n* starts from 000 and is incremented by 1. For example, if you create two instances and set the custom name to **dcs_demo**, the two instances are respectively named **dcs_demo-000** and **dcs_demo-001**.
  --port
    optional    integer    body    Change the port for connecting to the Redis instance. The port range is from 1 to 65535.
     After the port is changed, all connections to the Redis instance are interrupted, and services must connect to the new port.
     Only DCS Redis 4.0 and 5.0 instances support port change. DCS Redis 3.0 and Memcached instances do not support port change.
  --rename_commands.command
    optional    string    body    command-command
  --rename_commands.flushall
    optional    string    body    command-flushall
  --rename_commands.flushdb
    optional    string    body    command-flushdb
  --rename_commands.hgetall
    optional    string    body    command-hgetall
  --rename_commands.hscan
    optional    string    body    command-hscan
  --rename_commands.keys
    optional    string    body    command-keys
  --rename_commands.scan
    optional    string    body    command-scan
  --rename_commands.sscan
    optional    string    body    command-sscan
  --rename_commands.zscan
    optional    string    body    command-zscan
  --security_group_id
    optional    string    body    Security group ID.
    
     The value can be obtained from the VPC console or the API.
    
     This parameter is supported only by DCS Redis 3.0 instances.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DCS UpdateInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS UpdateInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "instance description",
    "instance_backup_policy": {
      "backup_type": "auto",
      "periodical_backup_plan": {
        "backup_at": [
          {}
        ],
        "begin_at": "16:00-17:00",
        "period_type": "weekly",
        "timezone_offset": "+0800"
      },
      "save_days": 1
    },
    "maintain_begin": "02:00:00",
    "maintain_end": "06:00:00",
    "name": "dcs002",
    "port": 6379,
    "rename_commands": {
      "command": "command1",
      "flushall": "flushall1",
      "flushdb": "flushdb1",
      "hgetall": "hgetall1",
      "hscan": "hscan2",
      "keys": "keys1",
      "scan": "scan1",
      "sscan": "sscan1",
      "zscan": "zscan1"
    },
    "security_group_id": "18e9309f-f81a-4749-bb21-f74576292162"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DCS UpdateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
