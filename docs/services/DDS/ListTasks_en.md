# ListTasks

This API is used to query tasks and details in the task center based on specified conditions.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    required    string    query    The end time. The format of the end time is "yyyy-mm-ddThh:mm:ssZ" and the end time must be later than the start time. The time span cannot be longer than 30 days.
    **T** is the separator between calendar and hourly notation of time. **Z** indicates the time zone offset.
  --start_time
    required    string    query    The start time. The format of the start time is "yyyy-mm-ddThh:mm:ssZ".
    **T** is the separator between calendar and hourly notation of time. **Z** indicates the time zone offset.
  --id
    optional    string    query    Task ID.
  --limit
    optional    integer    query    Number of records to be queried. The default value is **100**. The value must be a positive integer. The minimum value is **1** and the maximum value is **100**.
  --name
    optional    string    query    Task name. The value can be:
    - **CreateMongoDB**: Create a cluster instance.
    - **CreateMongoDBReplica**: Create a replica set instance.
    - **CreateMongoDBReplicaSingle**: Create a single node instance.
    - **EnlargeMongoDBVolume**: Scale up the storage capacity of a DB instance.
    - **ResizeMongoDBInstance**: Change the class of a DB instance of Community Edition.
    - **ResizeDfvMongoDBInstance**: Change the class of a DB instance of Enhanced Edition.
    - **EnlargeMongoDBGroup**: Add a node.
    - **ReplicaSetEnlargeNode**: Add a standby node to a replica set instance.
    - **AddReadonlyNode**: Add a read replica.
    - **RestartInstance**: Restart a cluster instance.
    - **RestartGroup**: Restart a cluster node group.
    - **RestartNode**: Restart a cluster node.
    - **RestartReplicaSetInstance**: Restart a replica set instance.
    - **RestartReplicaSingleInstance**: Restart a single node instance.
    - **SwitchPrimary**: Perform a primary/standby switchover.
    - **ModifyIp**: Change the private IP address.
    - **ModifySecurityGroup**: Modify a security group.
    - **ModifyPort**: Change the database port.
    - **BindPublicIP**: Bind an EIP.
    - **UnbindPublicIP**: Unbind an EIP.
    - **SwitchInstanceSSL**: Switch the SSL.
    - **AzMigrate**: Migrate a DB instance from one AZ to another.
    - **CreateIp**: Enable the shard/config IP address.
    - **ModifyOpLogSize**: Change the oplog size.
    - **RestoreMongoDB**: Restore a cluster instance to a new DB instance.
    - **RestoreMongoDB_Replica**: Restore a replica set instance to a new DB instance.
    - **RestoreMongoDB_Replica_Single**: Restore a single node instance to a new DB instance.
    - **RestoreMongoDB_Replica_PITR**: Restore a replica set instance to a specified point in time.
    - **MongodbSnapshotBackup**: Create a physical backup.
    - **MongodbSnapshotEBackup**: Create a snapshot backup.
    - **MongodbRestoreData2CurrentInstance**: Restore a backup to the original DB instance.
    - **MongodbRestoreData2NewInstance**: Restore a backup to a new DB instance.
    - **MongodbPitr2CurrentInstance**: Restore a backup to a specified time point of the original DB instance.
    - **MongodbPitr2NewInstance**: Restore a backup to a specified time point of a new DB instance.
    - **MongodbRecycleBackup**: Restore a backup from the recycle bin.
    - **MongodbRestoreTable**: Restore databases and tables to a specified point in time.
    - **UpgradeDatabaseVersion**: Upgrade the database patch.
  --offset
    optional    integer    query    Index offset. If **offset** is set to N, the resource query starts from the N+1 piece of data. The default value is **0**, indicating that the query starts from the first piece of data. The value must be a positive integer.
  --status
    optional    string    query    Task status. **Running** indicates that the task is being executed. **Completed** indicates that the task is completed. **Failed** indicates that the task fails.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS ListTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS ListTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "start_time": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS ListTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  jobs.[N].id
    string    Task ID.
  jobs.[N].name
    string    Task name.
  jobs.[N].instance_id
    string    DB instance ID.
  jobs.[N].instance_name
    string    DB instance name.
  jobs.[N].status
    string    Task status. **Running** indicates that the task is being executed. **Completed** indicates that the task is completed. **Failed** indicates that the task fails.
  jobs.[N].progress
    string    Task execution progress.
    NOTE:
    The execution progress (such as "60%", indicating the task execution progress is 60%) is displayed only when the task is being executed. Otherwise, "" is returned. Task execution progress.
  jobs.[N].fail_reason
    string    Task failure information.
  jobs.[N].created_at
    string    Creation time. The format is "yyyy-MM-ddTHH:mm:ssZ". **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
  jobs.[N].ended_at
    string    End time. The format is "yyyy-MM-ddTHH:mm:ssZ". **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
  total_count
    integer    Total number of tasks in the task list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n“total_count”：1，\n  \"jobs\": [\n    {\n      \"id\": \"2f406db7-bdc4-402f-9dc4-2c1b094a5f93\",\n      \"name\": \"RestartReplicaSetInstance\",\n      \"status\": \"Completed\",\n      \"created_at\": \"2022-09-05T06:24:14+0000\",\n      \"ended_at\": \"2022-09-05T06:25:43+0000\",\n      \"progress\": \"\",\n      \"instance_id\": \"1f311e6a299345d7bbc878874844e233in02\",\n      \"instance_name\": \"dds-6be2-fwyrestore\",\n      \"fail_reason\": \"\"\n    }\n  ]\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
