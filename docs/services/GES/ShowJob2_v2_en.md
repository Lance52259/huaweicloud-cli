# ShowJob2

This API is used to query the execution status of a task, such as ECS creation, ECS deletion, ECS batch operation, and NIC operation. Asynchronous APIs that are used to create, stop, start, delete, and import graphs will return job IDs after commands are sent. You can query the job execution status according to the job IDs.

- Service: GES (GES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/graphs/{{graph_id}}/jobs/{{job_id}}/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --graph_id
    required    string    path    Graph ID
  --job_id
    required    string    path    Job ID。
```

## Examples

```bash
hcloud GES ShowJob2/v2 --cli-profile=profileName --project_id=value --graph_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Job ID
  status
    string    The task status.
  job_type
    string    Task type.
  job_name
    string    Task name
  related_graph
    string    Associated graph name
  begin_time
    string    Job start time (UTC). The format is yyyy-MM-dd'T'HH:mm:ss.
  end_time
    string    Job end time (UTC). The format is yyyy-MM-dd'T'HH:mm:ss.
  job_detail.schema_path.[N].path
    string    OBS storage path
  job_detail.schema_path.[N].log
    string    Import log
  job_detail.schema_path.[N].status
    string    OBS file status
  job_detail.schema_path.[N].cause
    string    Import failure cause
  job_detail.schema_path.[N].total_lines
    integer    Total number of imported lines. The value -1 indicates that this field is not returned in the current version.
  job_detail.schema_path.[N].failed_lines
    integer    Lines failed to be imported. The value -1 indicates that this field is not returned in the current version.
  job_detail.schema_path.[N].successful_lines
    integer    Number of lines that are successfully imported. The value -1 indicates that this field is not returned in the current version.
  job_detail.edgeset_path.[N].path
    string    OBS storage path
  job_detail.edgeset_path.[N].log
    string    Import log
  job_detail.edgeset_path.[N].status
    string    OBS file status
  job_detail.edgeset_path.[N].cause
    string    Import failure cause
  job_detail.edgeset_path.[N].total_lines
    integer    Total number of imported lines. The value -1 indicates that this field is not returned in the current version.
  job_detail.edgeset_path.[N].failed_lines
    integer    Lines failed to be imported. The value -1 indicates that this field is not returned in the current version.
  job_detail.edgeset_path.[N].successful_lines
    integer    Number of lines that are successfully imported. The value -1 indicates that this field is not returned in the current version.
  job_detail.vertexset_path.[N].path
    string    OBS storage path
  job_detail.vertexset_path.[N].log
    string    Import log
  job_detail.vertexset_path.[N].status
    string    OBS file status
  job_detail.vertexset_path.[N].cause
    string    Import failure cause
  job_detail.vertexset_path.[N].total_lines
    integer    Total number of imported lines. The value -1 indicates that this field is not returned in the current version.
  job_detail.vertexset_path.[N].failed_lines
    integer    Lines failed to be imported. The value -1 indicates that this field is not returned in the current version.
  job_detail.vertexset_path.[N].successful_lines
    integer    Number of lines that are successfully imported. The value -1 indicates that this field is not returned in the current version.
  fail_reason
    string    Job failure cause
  job_progress
    number    Job execution progress. It is a reserved field, and not used currently.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "begin_time": "2018-11-27T21:39:00",
  "end_time": "2018-11-27T21:39:56",
  "job_detail": {
    "edgeset_path": [
      {
        "cause": null,
        "log": null,
        "path": "ges-ui/auDatas/list_set_edge.csv",
        "status": "success"
      }
    ],
    "schema_path": [
      {
        "cause": null,
        "log": null,
        "path": "ges-ui/auDatas/list_set_schema.xml",
        "status": "success"
      }
    ],
    "vertexset_path": [
      {
        "cause": null,
        "log": null,
        "path": "ges-ui/auDatas/list_set_vertex.csv",
        "status": "success"
      }
    ]
  },
  "job_id": "ff80808167f09aaa0167f19b35ec0305",
  "job_name": "ImportGraph",
  "job_progress": 0,
  "job_type": "GraphManagement",
  "related_graph": "GES_UI_AUTO",
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.8301",
  "error_msg": "can not find job, jobId is ff808081646e81d40164c5fb414b2b1a1"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
