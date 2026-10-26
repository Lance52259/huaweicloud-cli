# ListSearchFactoryEvents

Query event list

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/aiops/{{instance_id}}/event`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --instance_id
    required    string    path    DataArts Studio InstanceId.
  --workspace_id
    required    string    query    workspace id.
  --end_time
    optional    integer    query    Create a time retrieval interval, with a termination timestamp in milliseconds. The default is 23:59:59 of the current day. When start_time has a value, it cannot be empty, and the maximum query range is 180 days.
  --limit
    optional    integer    query    Return results in pages, specifying the maximum number of records per page. Range: [1,100]
    Default value: 10
  --name
    optional    string    query    baseline name.
  --offset
    optional    integer    query    The number of pages in the paged list, with a default value of 1. The value range is greater than or equal to 1.
  --order_by
    optional    string    query    Sorting rules, for example, "happen_time_ms asc asc" indicates sorting in ascending order according to priority. The following values are available:
    - happen_time_ms asc asc: in ascending order of trigger event occurrence.
    - happen_time_ms asc desc: Descending order by trigger event.
    The default setting is not to sort.
  --owner_name
    optional    string    query    owner name.
  --start_time
    optional    integer    query    Creates a time retrieval interval, starting from the timestamp, with a unit of milliseconds. The default is 0:00:00 of the current day. When end_time has a value, it cannot be empty.
  --status
    optional    string    query    event status:
    - NEW_DISCOVERY: NEW DISCOVERY
    - PROCESSING: PROCESSING
    - RESTORED: RESTORED
    - IGNORED: IGNORED
  --task_name
    optional    string    query    task name.
  --type
    optional    string    query    Event type:
    - ERROR: ERROR
    - SLOW_DOWN: SLOW DOWN
    
     The default setting is to query all event types.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListSearchFactoryEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSearchFactoryEvents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_by": "value",
    "owner_name": "value",
    "start_time": 1,
    "status": "value",
    "task_name": "value",
    "type": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListSearchFactoryEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  events.[N].id
    string    event id.
  events.[N].name
    string    event name.
  events.[N].type
    string    Event type, with values of ERROR and SLOW_DOWN.
  events.[N].status
    string    The event status can take values of NEW_DISCOVERY, PROCESSING, RESTORED, and IGNORED.
  events.[N].baseline_name
    string    baseline name.
  events.[N].task_name
    string    task name.
  events.[N].task_id
    string    task id.
  events.[N].task_version
    integer    task version.
  events.[N].happen_time
    integer    The occurrence timestamp, in milliseconds.
  events.[N].owner_name
    string    owner name.
  total
    integer    total.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "events": [
    {
      "baseline_name": "4031_shell",
      "happen_time": 1766010392378,
      "id": "1088289210953121954",
      "name": "4031_shell#Thu Dec 18 06:26:32 CST 2025#ERROR",
      "owner_name": "zhuangzhaodian",
      "status": "NEW_DISCOVERY",
      "task_id": "935334",
      "task_name": "job_4031_shell",
      "task_version": 3,
      "type": "ERROR"
    },
    {
      "baseline_name": "4541_shell",
      "happen_time": 1765985208900,
      "id": "2147524399834547463",
      "name": "4541_shell#Wed Dec 17 23:26:48 CST 2025#ERROR",
      "owner_name": "zhuangzhaodian",
      "status": "NEW_DISCOVERY",
      "task_id": "935332",
      "task_name": "job_0047111_shell",
      "task_version": 14,
      "type": "ERROR"
    }
  ],
  "total": 38
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.21203",
  "error_msg": "The value of parameter [workspace_id] does not exist, please check again its value."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
