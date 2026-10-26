# ListScheduleJobs

This API is used to obtain the scheduled tasks.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/scheduled-jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --end_time
    optional    string    query    End time. The format is yyyy-mm-ddThh:mm:ssZ. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed. The value is empty unless the instance creation is complete.
  --instance_id
    optional    string    query    Instance ID, which uniquely identifies an instance.
  --job_id
    optional    string    query    Task ID.
  --job_name
    optional    string    query    Task scheduling type.
  --limit
    optional    string    query    Number of query records. Default value: **10**
  --offset
    optional    string    query    Index offset. The query starts from the first piece of data. The default value is **1**. The value must be a number and cannot be a negative number.
  --start_time
    optional    string    query    Start time. The format is yyyy-mm-ddThh:mm:ssZ. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed. The value is empty unless the instance creation is complete.
  --status
    optional    string    query    Task execution status.
    Value:
    - **Running**: The task is being executed.
    - **Completed**: The task is successfully executed.
    -**Failed**: The task failed to be executed.
    - **Pending**: The task is not executed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListScheduleJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListScheduleJobs --skeleton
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
    "instance_id": "value",
    "job_id": "value",
    "job_name": "value",
    "limit": "value",
    "offset": "value",
    "start_time": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ListScheduleJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  schedules.[N].job_id
    string    Task ID.
  schedules.[N].instance_id
    string    Instance ID.
  schedules.[N].instance_name
    string    Instance name.
  schedules.[N].instance_status
    string    Instance status.
    Value:
    - **createfail**: The instance failed to be created.
    - **creating**: The instance is being created.
    - **normal**: The instance is running properly.
    - **abnormal**: The instance is abnormal.
    - **deleted**: The instance has been deleted.
  schedules.[N].project_id
    string    Project ID of a tenant in a region.
  schedules.[N].job_name
    string    **Definition**
    Task name.
    
    **Range**
    - **PROXY_VERSION_UPGRADE**: upgrading the version of a proxy instance
    - **VERSION_UPGRADE**: upgrading the version of a DB instance
    - **RESIZE_FLAVOR**: changing instance specifications
    - **REBOOT_NODE**: rebooting a node
    - **REBOOT_INSTANCE**: rebooting a DB instance
  schedules.[N].create_time
    string    Time when a task was created. The format is yyyy-mm-ddThh:mm:ssZ. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed. The value is empty unless the instance creation is complete.
  schedules.[N].start_time
    string    Task start time. The format is yyyy-mm-ddThh:mm:ssZ. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed. The value is empty unless the instance creation is complete.
  schedules.[N].end_time
    string    Task end time. The format is yyyy-mm-ddThh:mm:ssZ. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed. The value is empty unless the instance creation is complete.
  schedules.[N].job_status
    string    Task execution status.
    Value:
    - **Pending**: The task is delayed and not executed.
    - **Running**: The task is being executed.
    - **Completed**: The task is successfully executed.
    -**Failed**: The task failed to be executed.
  schedules.[N].datastore_type
    string    Database type.
  schedules.[N].target_config
    object    Instance configuration information, such as specifications.
  schedules.[N].proxy_id
    string    **Definition**
    
    Proxy instance ID, which is compliant with the UUID format.
    
    **Range**
    
    The value contains 36 characters with a suffix of **po01**. Only letters and digits are allowed.
  schedules.[N].proxy_name
    string    **Definition**
    
    Proxy instance name.
    
    **Range**
    
    N/A
  total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "schedules": [
    {
      "create_time": "2018-08-06T10:41:14+0000",
      "datastore_type": "gaussdb-mysql",
      "end_time": "2018-08-06T10:41:14+0000",
      "instance_id": "79bc540dd4d6432784894a981fdfacfcin07",
      "instance_name": "gauss-f821",
      "instance_status": "BUILD",
      "job_id": "56d3c1138dcf4f1da73b0170700c78d0",
      "job_name": "VERSION_UPGRADE",
      "job_status": "Completed",
      "project_id": "053f533ead80d5102f0cc012e8d468a4",
      "proxy_id": "e87088f0b6a345e79db19d57c41fde15po01",
      "proxy_name": "proxy_name_1",
      "start_time": "2018-08-06T10:41:14+0000",
      "target_config": {
        "cpu": "2",
        "flavor": "gaussdb.mysql.xlarge.arm.4",
        "mem": "8"
      }
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
