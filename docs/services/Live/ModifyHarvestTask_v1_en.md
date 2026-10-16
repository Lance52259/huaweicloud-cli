# ModifyHarvestTask

Modify a Live2VOD Task

- Service: Live (Live)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/ott/harvest/task`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Access-Control-Allow-External
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-External** must be carried to access the service.
  --Access-Control-Allow-Internal
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-Internal** must be carried to access the service.
  --job_id
    required    string    body    Task ID
  --app_name
    optional    string    body    Group name or application name
  --domain
    optional    string    body    Ingest domain name
  --end_time
    optional    integer    body    End time, which is a Unix timestamp, in seconds.
  --event_name
    optional    string    body    Event Name
  --id
    optional    string    body    Channel ID
  --package_info.packaging_group_id
    optional    string    body    VOD packing information, which is the ID of the repackaging template. The template ID is queried by VOD.
  --package_info.resource_id
    optional    string    body    DRM resourceID
  --start_time
    optional    integer    body    Start time, which is a Unix timestamp, in seconds.
  --task_desc
    optional    string    body    Task Description
```

## Examples

1. Run `hcloud Live ModifyHarvestTask/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ModifyHarvestTask/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "app_name": "value",
    "domain": "value",
    "end_time": 1,
    "event_name": "value",
    "id": "value",
    "job_id": "value",
    "package_info": {
      "packaging_group_id": "value",
      "resource_id": "value"
    },
    "start_time": 1,
    "task_desc": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Live ModifyHarvestTask/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  "create_time": 1716608646,
  "domain": "push.testott.hls.com",
  "end_time": 32535086450,
  "event_name": "event_name xxx",
  "id": "test",
  "job_id": "domain_appName_id_startTime_endTime",
  "max_retry_cnt": 0,
  "package_info": {
    "packageing_group_id": null,
    "resource_id": null
  },
  "start_time": 32535086400,
  "status": "UNSTART",
  "task_desc": "task_desc xxx"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "the harvest job is not exist"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
