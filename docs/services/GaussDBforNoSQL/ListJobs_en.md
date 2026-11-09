# ListJobs

Query the task list and details. By default, the task list is queried.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    optional    string    query    The query end time is the current time by default. The format is yyyy-mm-ddThh:mm:ssZ. The time span is not more than 30 days.
    Where T refers to the start of a certain time and Z refers to the time zone offset.
  --id
    optional    string    query    Task ID.
  --limit
    optional    integer    query    Number of query records. The value is 10 20 50. The default value is 50.
  --name
    optional    string    query    The name of the task. The corresponding values are as follows:
    - "CreateInstance" : creates an instance
    - "RestoreNewInstance" : restores to a new instance
    - "EnlargeInstance" : enlarges instances
    - "ReduceInstance" : indicates the reduction instance
    - "RestartInstance" : restarts the instance
    - "RestartNode" : Restarts the node
    - "EnlargeInstanceVolume" : enlarges instance disks
    - "ReduceInstanceVolume" : Shrink instance disks
    - "ResizeInstance" : indicates the instance of the specification change
    - UpgradeDbVersion: indicates to upgrade the database version
    - "BindPublicIP" : binds the public IP address
    - "UnbindPublicIP" : unbind the public IP address
    - "DeleteInstance" : deletes an instance
    - "EnlargeInstanceColdVolume" : cold storage capacity instance
    - "AddInstanceColdVolume" : adds instance cold storage
    - "ModifySecurityGroup" : modifies the security group
    - "ModifyCcmCert" : modifies the CCM certificate
    - "ModifyPort" : modifies the port
    - "ConstructDisasterRecovery" : structural Disaster relations
    - "DeConstructDisasterRecovery" : remove disaster
    - "SwitchOverDisasterRecovery" : switch Disaster
    - "BuildBiActiveInstance" : builds a hypermetro instance
    - ReleaseBiActiveInstance: Releases the hypermetro instance relationship
    - BackupInstance: indicates the backup instance
  --offset
    optional    integer    query    Index position, offset. The query starts after the data in the first data strip is offset. The default value is 0 (if the data in the first data strip is offset, the query starts from the first data strip). The value must be a number and cannot be negative.
  --start_time
    optional    string    query    The default query start time is 30 days before the current time. The format is yyyy-mm-ddThh:mm:ssZ.
    Where T refers to the start of a certain time and Z refers to the time zone offset.
  --status
    optional    string    query    Task status: The value Running indicates that the task is being executed. If the value is "Completed", the system is completed. If the value is Failed, the system fails.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ListJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ListJobs --skeleton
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
hcloud GaussDBforNoSQL ListJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  jobs.[N].end_time
    string    End time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    Where T refers to the beginning of a time; Z refers to the time zone offset [for example, Beijing time offset is shown as +0800.] (tag:hc)
  jobs.[N].fail_reason
    string    indicates the error information when the task fails to be executed.
  jobs.[N].id
    string    indicates the task ID
  jobs.[N].instance.id
    string    indicates the instance ID.
  jobs.[N].instance.name
    string    indicates the instance name.
  jobs.[N].name
    string    indicates the instance name.
  jobs.[N].progress
    string    Task execution progress.
    > The task progress is displayed only when the task is in the executing state. For example, 60% indicates that the task progress is 60%. Otherwise, the task progress is displayed.
  jobs.[N].start_time
    string    Creation time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    Where T refers to the beginning of a time; Z refers to the time zone offset [for example, Beijing time offset is shown as +0800.] (tag:hc)
  jobs.[N].status
    string    Task execution status.
    Value:
    Running: indicates that the task is being executed.
    Completed: The task is executed successfully.
    Failed: Task execution failed.
    
    Enumeration values:
    Running
    Completed
    Failed
  total_count
    integer    Task list total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "end_time": "2023-09-12T06:44:03+0000",
      "fail_reason": "",
      "id": "6f85e061-04dd-42e7-86d6-d3b1e40aac2e",
      "instance": {
        "id": "27a045b6bf9e46f691f81366d398cb04in06",
        "name": "nosql-12f5"
      },
      "name": "CreateCassandra",
      "progress": "14%",
      "start_time": "2023-09-12T06:44:01+0000",
      "status": "Running"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
