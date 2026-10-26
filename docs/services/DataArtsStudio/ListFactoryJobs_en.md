# ListFactoryJobs

Query the job list, supporting filtering by job type, name, ID, status, tags, data connection, etc.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --connection_name
    optional    string    query    Data connection name, filter jobs by data connection.
  --job_id
    optional    string    query    Job ID, supports multiple IDs separated by commas, up to 50 IDs, total length not exceeding 1000 characters.
    Each ID must be purely numeric.
  --job_name
    optional    string    query    Job Name
  --job_type
    optional    string    query    Job Type:
     - REAL_TIME: real-time processing
     - BATCH: batch processing
  --limit
    optional    integer    query    paging parameter: limit number per
  --match_all_tags
    optional    boolean    query    Tag matching mode:
     - false: Return if any tag matches (OR mode)
     - true: Return only if all tags match (AND mode)
  --need_alarms
    optional    boolean    query    Whether to return job alarm information, default is false.
  --offset
    optional    integer    query    paging parameter: number of pages
  --sink_name
    optional    string    query    Sink data name, filter jobs by sink data name.
  --sink_type
    optional    string    query    Sink data type, filter jobs by sink data type.
  --source_name
    optional    string    query    Source data name, filter jobs by source data name.
  --source_type
    optional    string    query    Source data type, filter jobs by source data type.
  --status
    optional    string    query    Job status, supports multiple statuses separated by commas.
    Batch job statuses:
     - SCHEDULING: Scheduling
     - STOPPED: Stopped
     - PAUSED: Paused
    Real-time job statuses:
     - STARTING: Starting
     - NORMAL: Normal
     - EXCEPTION: Exception
     - STOPPING: Stopping
     - STOPPED: Stopped
     - PAUSE: Paused
     - ABNORMAL: Abnormal
  --tags
    optional    string    query    Job tags, multiple tags separated by commas.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListFactoryJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListFactoryJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "connection_name": "value",
    "job_id": "value",
    "job_name": "value",
    "job_type": "value",
    "limit": 1,
    "match_all_tags": true,
    "need_alarms": true,
    "offset": 1,
    "sink_name": "value",
    "sink_type": "value",
    "source_name": "value",
    "source_type": "value",
    "status": "value",
    "tags": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListFactoryJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of jobs.
  jobs.[N].name
    string    Job name.
  jobs.[N].job_type
    string    Job type:
    - BATCH: Batch job
    - REAL_TIME: Real-time job
  jobs.[N].status
    string    Job status.
  jobs.[N].create_user
    string    Job creator.
  jobs.[N].create_time
    integer    Job creation time, 13-digit timestamp.
  jobs.[N].start_time
    integer    Job start time, 13-digit timestamp.
  jobs.[N].end_time
    integer    Job end time, 13-digit timestamp.
  jobs.[N].last_instance_status
    string    Last instance run status.
  jobs.[N].last_instance_end_time
    integer    Last instance end time, 13-digit timestamp.
  jobs.[N].owner
    string    Job owner.
  jobs.[N].last_update_user
    string    Last update user.
  jobs.[N].priority
    integer    Job priority.
  jobs.[N].flink_job_info
    string    Flink job information.
  jobs.[N].path
    string    Job path.
  jobs.[N].single_node_job_flag
    boolean    Whether it is a single-node job.
  jobs.[N].alarms.[N].alarmType
    string    Alarm type.
  jobs.[N].alarms.[N].topicUrn
    string    Message notification topic URN.
  jobs.[N].last_update_time
    integer    Last update time, 13-digit timestamp.
  jobs.[N].single_node_job_type
    string    Single-node job type.
  jobs.[N].empty_running_job
    string    Empty running job flag.
  jobs.[N].next_plan_time
    string    Next scheduled execution time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "alarms": [
        {
          "alarmType": "string",
          "topicUrn": "string"
        }
      ],
      "create_time": 0,
      "create_user": "string",
      "empty_running_job": "string",
      "end_time": 0,
      "flink_job_info": "string",
      "job_type": "string",
      "last_instance_end_time": 0,
      "last_instance_status": "string",
      "last_update_time": 0,
      "last_update_user": "string",
      "name": "string",
      "next_plan_time": "string",
      "owner": "string",
      "path": "string",
      "priority": 0,
      "single_node_job_flag": true,
      "single_node_job_type": "string",
      "start_time": 0,
      "status": "string"
    }
  ],
  "total": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.3051",
  "error_msg": "The request parameter is invalid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
