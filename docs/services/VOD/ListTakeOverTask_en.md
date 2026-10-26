# ListTakeOverTask

Queries OBS inventory hosting tasks

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/asset/obs/host/stock/task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --page
    optional    integer    query    Page number. The default value is 0.
  --size
    optional    integer    query    Number of records on each page.
    
    The value defaults to 10 and ranges from 1 to 100. This parameter is invalid when task_id is specified.
  --status
    optional    string    query    Task status
  --task_id
    optional    string    query    Task ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD ListTakeOverTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ListTakeOverTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "page": 1,
    "size": 1,
    "status": "value",
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD ListTakeOverTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tasks.[N].bucket
    string    Bucket name
  tasks.[N].object
    string    Directory/file name
  tasks.[N].host_type
    integer    Hosting type
    
    Possible values:
    - 0: Files are stored in a VOD bucket.
    - 1: Files are stored in a tenant bucket.
    - 2: Files are stored in a tenant bucket and the storage directory is the same as that of the source file.
  tasks.[N].output_bucket
    string    Output bucket
  tasks.[N].output_path
    string    Output path
  tasks.[N].task_id
    string    Task ID
  tasks.[N].suffix.[N]
    array<string>    Hosted file type
  tasks.[N].template_group_name
    string    Transcoding template group
  tasks.[N].create_time
    string    Creation time
  tasks.[N].end_time
    string    End time
  tasks.[N].status
    string    Task status
  tasks.[N].exec_desc
    string    Execution description of media file tasks
  total
    integer    Number of tasks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "20210629074248",
  "end_time": "20210629074250",
  "exec_desc": null,
  "host_type": 0,
  "object": "play_violin.mp4",
  "output_bucket": "",
  "output_path": null,
  "status": "SUCCEED",
  "suffix": [],
  "task_id": "973",
  "tasks": [
    {
      "bucket": "obs-test"
    }
  ],
  "template_group_name": null,
  "total": 1
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
