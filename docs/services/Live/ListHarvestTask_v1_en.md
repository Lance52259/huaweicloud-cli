# ListHarvestTask

Query Live2VOD Tasks, can be queried in batches.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/ott/harvest/task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Access-Control-Allow-External
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-External** must be carried to access the service.
  --Access-Control-Allow-Internal
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-Internal** must be carried to access the service.
  --app_name
    optional    string    query    Group name or application name
  --domain
    optional    string    query    Ingest domain name
  --end_time
    optional    integer    query    Indicates the end time. The value is a Unix timestamp, in seconds.
  --event_name
    optional    string    query    Event Name
  --id
    optional    string    query    Channel ID
  --job_id
    optional    string    query    Task ID
  --limit
    optional    integer    query    Number of records on each page. The value ranges from 1 to 100. The default value is 10.
  --offset
    optional    integer    query    Indicates the offset from which the query starts. The value of offset is greater than or equal to 0.
  --start_time
    optional    integer    query    Indicates the start time. The value is a Unix timestamp, in seconds.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListHarvestTask/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListHarvestTask/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "domain": "value",
    "end_time": 1,
    "event_name": "value",
    "id": "value",
    "job_id": "value",
    "limit": 1,
    "offset": 1,
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListHarvestTask/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total Number of Tasks
  harvest_tasks.[N].job_id
    string    Task ID
  harvest_tasks.[N].domain
    string    Ingest domain name
  harvest_tasks.[N].app_name
    string    Group name or application name
  harvest_tasks.[N].id
    string    Channel ID
  harvest_tasks.[N].start_time
    integer    Start time, which is a Unix timestamp, in seconds.
  harvest_tasks.[N].end_time
    integer    End time, which is a Unix timestamp, in seconds.
  harvest_tasks.[N].create_time
    integer    Task creation time, which is a Unix timestamp, in seconds.
  harvest_tasks.[N].event_name
    string    Event Name
  harvest_tasks.[N].task_desc
    string    Task Description
  harvest_tasks.[N].status
    string    Task status. The value can be UNSTART, IN_PROGRESS, SUCCEEDED, or FAIL.
  harvest_tasks.[N].max_retry_cnt
    integer    Maximum number of retry times when a task is in the Failed state.
  harvest_tasks.[N].package_info.packaging_group_id
    string    VOD packing information, which is the ID of the repackaging template. The template ID is queried by VOD.
  harvest_tasks.[N].package_info.resource_id
    string    DRM resourceID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "harvest_tasks": [
    {
      "app_name": "ott",
      "create_time": 1716608646,
      "domain": "push.testott.hls.com",
      "end_time": 1716608846,
      "event_name": "event_name xxx",
      "id": "test",
      "job_id": "domain_appName_id_startTime_endTime",
      "package_info": {
        "packageing_group_id": null,
        "resource_id": null
      },
      "start_time": 1716608446,
      "task_desc": "task_desc xxx"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
