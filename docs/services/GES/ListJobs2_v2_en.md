# ListJobs2

This API is used to query asynchronous job details in the job center on the management plane. Asynchronous jobs include creating, closing, starting, deleting, adding, importing, exporting, and upgrading graphs, as well as adding backups.

- Service: GES (GES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/graphs/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    optional    string    query    Job end date. Currently, only the date is supported. The format is yyyy-MM-dd, for example, 2019-03-27.
  --graph_name
    optional    string    query    Associated graph name
  --limit
    optional    string    query    Maximum number of resources displayed on a single page. The default value is 10.
  --offset
    optional    string    query    Start position of the request. The default value is 0.
  --start_time
    optional    string    query    Job start date. Currently, only the date is supported. The format is yyyy-MM-dd, for example, 2019-03-27.
  --status
    optional    string    query    The task status. Options:
    
    - running
    - waiting
    - success
    - failed
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GES ListJobs2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GES ListJobs2/v2 --skeleton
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
    "graph_name": "value",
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
hcloud GES ListJobs2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_count
    integer    Total number of jobs
  job_list.[N].job_id
    string    Job ID
  job_list.[N].status
    string    The task status
  job_list.[N].job_type
    string    Task type.
  job_list.[N].job_name
    string    Task name
  job_list.[N].related_graph
    string    Associated graph name
  job_list.[N].begin_time
    string    Job start time (UTC). The format is yyyy-MM-dd'T'HH:mm:ss.
  job_list.[N].end_time
    string    Job end time (UTC). The format is yyyy-MM-dd'T'HH:mm:ss.
  job_list.[N].job_detail.schema_path.[N].path
    string    OBS storage path
  job_list.[N].job_detail.schema_path.[N].log
    string    Import log
  job_list.[N].job_detail.schema_path.[N].status
    string    OBS file status
  job_list.[N].job_detail.schema_path.[N].cause
    string    Import failure cause
  job_list.[N].job_detail.schema_path.[N].total_lines
    integer    Total number of imported lines. The value -1 indicates that this field is not returned in the current version.
  job_list.[N].job_detail.schema_path.[N].failed_lines
    integer    Lines failed to be imported. The value -1 indicates that this field is not returned in the current version.
  job_list.[N].job_detail.schema_path.[N].successful_lines
    integer    Number of lines that are successfully imported. The value -1 indicates that this field is not returned in the current version.
  job_list.[N].job_detail.edgeset_path.[N].path
    string    OBS storage path
  job_list.[N].job_detail.edgeset_path.[N].log
    string    Import log
  job_list.[N].job_detail.edgeset_path.[N].status
    string    OBS file status
  job_list.[N].job_detail.edgeset_path.[N].cause
    string    Import failure cause
  job_list.[N].job_detail.edgeset_path.[N].total_lines
    integer    Total number of imported lines. The value -1 indicates that this field is not returned in the current version.
  job_list.[N].job_detail.edgeset_path.[N].failed_lines
    integer    Lines failed to be imported. The value -1 indicates that this field is not returned in the current version.
  job_list.[N].job_detail.edgeset_path.[N].successful_lines
    integer    Number of lines that are successfully imported. The value -1 indicates that this field is not returned in the current version.
  job_list.[N].job_detail.vertexset_path.[N].path
    string    OBS storage path
  job_list.[N].job_detail.vertexset_path.[N].log
    string    Import log
  job_list.[N].job_detail.vertexset_path.[N].status
    string    OBS file status
  job_list.[N].job_detail.vertexset_path.[N].cause
    string    Import failure cause
  job_list.[N].job_detail.vertexset_path.[N].total_lines
    integer    Total number of imported lines. The value -1 indicates that this field is not returned in the current version.
  job_list.[N].job_detail.vertexset_path.[N].failed_lines
    integer    Lines failed to be imported. The value -1 indicates that this field is not returned in the current version.
  job_list.[N].job_detail.vertexset_path.[N].successful_lines
    integer    Number of lines that are successfully imported. The value -1 indicates that this field is not returned in the current version.
  job_list.[N].fail_reason
    string    Job failure cause
  job_list.[N].job_progress
    number    Job execution progress. It is a reserved field, and not used currently.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_count": 2,
  "job_list": [
    {
      "begin_time": "2018-12-17T12:55:40",
      "end_time": "2018-12-17T12:56:32",
      "job_detail": {
        "edgeset_path": [
          {
            "cause": null,
            "log": null,
            "path": "hkmovie/edge.csv",
            "status": "success"
          }
        ],
        "schema_path": [
          {
            "cause": null,
            "log": null,
            "path": "hkmovie/schema.xml",
            "status": "success"
          }
        ],
        "vertexset_path": null
      },
      "job_id": "ff80808167bb90340167bc3c7b5b026a",
      "job_name": "ImportGraph",
      "job_progress": 0,
      "job_type": "GraphManagement",
      "related_graph": "test1217",
      "status": "success"
    },
    {
      "begin_time": "2018-12-17T13:31:14",
      "end_time": "2018-12-17T13:34:48",
      "job_id": "ff80808167bb90340167bc5d0b1d0358",
      "job_name": "DeleteGraph",
      "job_progress": 0,
      "job_type": "GraphManagement",
      "related_graph": "test1218",
      "status": "success"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.9999",
  "error_msg": "failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
