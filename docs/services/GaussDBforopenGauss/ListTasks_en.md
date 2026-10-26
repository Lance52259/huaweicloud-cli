# ListTasks

This API is used to query the tasks in the task center.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --end_time
    optional    string    query    **Definition**:
    End time. The value is a UNIX timestamp, in milliseconds. The time zone is UTC.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    N/A
    **Range**:
    1–100
    **Default Value**:
    100
  --name
    optional    string    query    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --offset
    optional    integer    query    **Definition**:
    Index offset.
    **Constraints**:
    N/A
    **Range**:
    0–2,147,483,647
    **Default Value**:
    0: The query starts from the first data record.
  --start_time
    optional    string    query    **Definition**:
    Start time. The value is a UNIX timestamp, in milliseconds. The time zone is UTC.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --status
    optional    string    query    **Definition**:
    Task status.
    **Constraints**:
    N/A
    **Range**:
    Running: The task is running.  Completed: The task is complete.  Failed: The task failed.
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListTasks --skeleton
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
hcloud GaussDBforopenGauss ListTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tasks.[N].instance_info.instance_id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  tasks.[N].instance_info.instance_name
    string    **Definition**:
    Instance name in the current region.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  tasks.[N].instance_info.instance_status
    string    **Definition**:
    Instance status in the current region.
    **Constraints**:
    N/A
    **Range**:
    BUILD: The instance is being created.  BUILD_FAILED: The instance failed to be created.  ACTIVE: The instance is normal.  FAILED: The instance is abnormal.  FROZEN: The instance is frozen.  MODIFYING: The storage is being scaled up, or instance specifications are being changed.  EXPANDING: Read replicas, CNs, or DN shards are being added to the instance.  REBOOTING: The instance is being rebooted.  REDUCING: Read replicas are being deleted.  UPGRADING: The instance is being upgraded.  RESTORING: The instance is being restored.  SWITCHOVER: A primary/standby switchover is being performed.  MIGRATING: The instance is being migrated.  BACKING UP: The instance is being backed up.  UPGRADE TO BE OBSERVED: The instance upgrade is in the observation period.  MODIFYING DATABASE PORT: The database port is being changed.  STORAGE FULL: The instance storage is full.  REPAIRING: The instance is being repaired.  SHUTDOWN: The instance is stopped.
    **Default Value**:
    N/A
  tasks.[N].job_id
    string    **Definition**:
    ID of the job for creating an instance.  This parameter is returned only when pay-per-use instances are created.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  tasks.[N].name
    string    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  tasks.[N].status
    string    **Definition**:
    Instance status.  This parameter is returned only when pay-per-use instances are created.
    **Constraints**:
    N/A
    **Range**:
    BUILD: The instance is being created.
    **Default Value**:
    N/A
  tasks.[N].process
    string    **Definition**:
    Task progress, in %.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  tasks.[N].created_at
    string    **Definition**:
    Creation time, in UTC format. For example, 2018-05-18T06:49:06Z.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  tasks.[N].ended_at
    string    **Definition**:
    End time. The format is yyyy-mm-ddThh:mm:ssZ.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  tasks.[N].fail_reason
    string    **Definition**:
    Failure cause.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  total_count
    integer    **Definition**:
    Total number of instances.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    {
      "created_at": 1659344800845,
      "ended_at": 1659345296347,
      "fail_reason": 500000,
      "instance_info": {
        "instance_id": "ce2dce50f365430abe161bab79495a6ein14",
        "instance_name": "gauss-6568-zzh",
        "instance_status": "creating"
      },
      "job_id": "03bc055a-135c-4245-8bd8-b0bc6d3350b3",
      "name": "CreateGaussDBV5Instance",
      "process": "",
      "status": "Failed"
    },
    {
      "created_at": 1660198168706,
      "ended_at": 1660198535229,
      "fail_reason": null,
      "instance_info": {
        "instance_id": "20ba433bd7ee40da9cf35064f04f9e4cin14",
        "instance_name": "gauss-7875-lt-m",
        "instance_status": "deleted"
      },
      "job_id": "2cc16e0b-75ab-4a28-9453-16517e990bba",
      "name": "DeleteGaussDBV5Instance",
      "process": "",
      "status": "Completed"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
