# CreateHarvestTask

Create a Live2VOD task.

- Service: Live (Live)
- API Version: v1
- Request: `POST /v1/{{project_id}}/ott/harvest/task`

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
    required    string    body    Group name or application name
  --domain
    required    string    body    Ingest domain name
  --end_time
    required    integer    body    End time, which is a Unix timestamp, in seconds.
  --event_name
    required    string    body    Event Name
  --id
    required    string    body    Channel ID
  --start_time
    required    integer    body    Start time, which is a Unix timestamp, in seconds.
  --package_info.packaging_group_id
    optional    string    body    VOD packing information, which is the ID of the repackaging template. The template ID is queried by VOD.
  --package_info.resource_id
    optional    string    body    DRM resourceID
  --task_desc
    optional    string    body    Task Description
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live CreateHarvestTask/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live CreateHarvestTask/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_name": "live",
    "domain": "www.huaweiott.pushdomain.com",
    "end_time": 1716610000,
    "event_name": "xxxx event",
    "id": "channelId",
    "package_info": {
      "packaging_group_id": "vod_group_id",
      "resource_id": "resource_id"
    },
    "start_time": 0,
    "task_desc": "Task Description xxx"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live CreateHarvestTask/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID
  domain
    string    Ingest domain name
  app_name
    string    Group name or application name
  id
    string    Channel ID
  start_time
    integer    Start time, which is a Unix timestamp, in seconds.
  end_time
    integer    End time, which is a Unix timestamp, in seconds.
  create_time
    integer    Task creation time, which is a Unix timestamp, in seconds.
  event_name
    string    Event Name
  task_desc
    string    Task Description
  status
    string    Task status. The value can be UNSTART, IN_PROGRESS, SUCCEEDED, or FAIL.
  max_retry_cnt
    integer    Maximum number of retry times when a task is in the Failed state.
  package_info.packaging_group_id
    string    VOD packing information, which is the ID of the repackaging template. The template ID is queried by VOD.
  package_info.resource_id
    string    DRM resourceID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_name": "ott",
  "create_time": 1716608746,
  "domain": "push.testott.hls.com",
  "end_time": 1716608446,
  "event_name": "event_name xxx",
  "id": "test",
  "job_id": "domain_appName_id_startTime_endTime",
  "max_retry_cnt": 0,
  "package_info": {
    "packageing_group_id": null,
    "resource_id": null
  },
  "start_time": 1716608446,
  "task_desc": "task_desc xxx"
}
```
### Error response example (HTTP 400)

```json
{
  "app_name": "ott",
  "domain": "pushtest.perf.huaweicloud.com",
  "error_code": "LIVE.103011018",
  "error_msg": "The resource to create is already exists",
  "id": "live2vod"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
