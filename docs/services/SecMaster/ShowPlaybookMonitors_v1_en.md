# ShowPlaybookMonitors

Playbook Running Monitoring (Offline Soon)

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/{{playbook_id}}/monitor`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --playbook_id
    required    string    path    Playbook ID.
  --workspace_id
    required    string    path    Workspace ID.
  --end_time
    required    string    query    End time. ISO 8601 format: YYYY-MM-DDTHH:mm:ss.ms+timezone. Example: 2021-01-30T23:00:00Z+0800. The time zone is the one where the playbook instance was generated. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  --start_time
    required    string    query    Start time. ISO 8601 format: YYYY-MM-DDTHH:mm:ss.ms+timezone. Example: 2021-01-30T23:00:00Z+0800. The time zone is the one where the playbook instance was generated. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  --version_query_type
    required    string    query    Playbook version type. The options are: 
    **ALL**: All versions; **VALID**: Valid versions; **DELETED**: Deleted versions.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ShowPlaybookMonitors/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ShowPlaybookMonitors/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "playbook_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "end_time": "value",
    "start_time": "value",
    "version_query_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ShowPlaybookMonitors/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  data.total_instance_run_num
    integer    Total execution times.
  data.schedule_instance_run_num
    integer    Number of scheduled executions.
  data.event_instance_run_num
    integer    Number of time-triggered executions.
  data.average_run_time
    number    Average running duration.
  data.min_run_time_instance.playbook_instance_id
    string    Playbook instance ID.
  data.min_run_time_instance.playbook_instance_name
    string    Playbook instance name.
  data.min_run_time_instance.playbook_instance_run_time
    number    Playbook instance running time.
  data.max_run_time_instance.playbook_instance_id
    string    Playbook instance ID.
  data.max_run_time_instance.playbook_instance_name
    string    Playbook instance name.
  data.max_run_time_instance.playbook_instance_run_time
    number    Playbook instance running time.
  data.total_instance_num
    integer    Total number of playbook instances.
  data.success_instance_num
    integer    Number of instances that have been executed successfully.
  data.fail_instance_num
    integer    Number of instances that failed to be executed.
  data.terminate_instance_num
    integer    Number of terminated instances.
  data.running_instance_num
    integer    Number of running instances.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "average_run_time": 9999999999,
    "event_instance_run_num": 99999999,
    "fail_instance_num": 99999999,
    "max_run_time_instance": {
      "playbook_instance_id": "string",
      "playbook_instance_name": "string",
      "playbook_instance_run_time": 9999999999
    },
    "min_run_time_instance": {
      "playbook_instance_id": "string",
      "playbook_instance_name": "string",
      "playbook_instance_run_time": 9999999999
    },
    "running_instance_num": 99999999,
    "schedule_instance_run_num": 99999999,
    "success_instance_num": 99999999,
    "terminate_instance_num": 99999999,
    "total_instance_num": 99999999,
    "total_instance_run_num": "Unknown Type: in"
  },
  "message": ""
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
