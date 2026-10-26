# ListRecords

Obtaining the Build Record List of a Specified Project

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/record/{{build_project_id}}/records`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --build_project_id
    required    string    path    Build project ID. It is a 36-character string that includes digits and lowercase letters.
  --branches
    optional    array<string>    query    List of branches to be searched for.
  --from_date
    optional    string    query    Query start time in the format of yyyy-MM-dd HH:mm:ss.
  --limit
    optional    integer    query    Number of items displayed on each page. The value is no more than 100.
  --page
    optional    integer    query    Page number, indicating that the query starts from this page. The value is no less than 0.
  --tags
    optional    array<string>    query    List of tags to be searched for.
  --to_date
    optional    string    query    Query end time in the format of yyyy-MM-dd HH:mm:ss.
  --triggers
    optional    array<string>    query    List of trigger types to be searched for.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsBuild ListRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild ListRecords --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "build_project_id": "value"
  },
  "query": {
    "branches": [
      "value1"
    ],
    "from_date": "value",
    "limit": 1,
    "page": 1,
    "tags": [
      "value1"
    ],
    "to_date": "value",
    "triggers": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsBuild ListRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.pagination.page
    integer    Page number.
  result.pagination.limit
    integer    Number of items per page.
  result.pagination.total
    integer    Total number of items.
  result.data.[N].id
    string    Unique ID.
  result.data.[N].status
    string    Status.
  result.data.[N].status_code
    integer    Status code.
  result.data.[N].create_time
    string    Creation time.
  result.data.[N].schedule_time
    string    Wait time.
  result.data.[N].queued_time
    string    Queuing time.
  result.data.[N].start_time
    string    Start time.
  result.data.[N].finish_time
    string    Completion time.
  result.data.[N].duration
    integer    Duration.
  result.data.[N].build_duration
    integer    Build time.
  result.data.[N].pending_duration
    integer    Wait time.
  result.data.[N].project_id
    string    Project ID.
  result.data.[N].display_name
    string    Subtask name.
  result.data.[N].trigger_name
    string    Name of the user who triggers the task.
  result.data.[N].group_name
    string    Group name.
  result.data.[N].execution_id
    string    CloudOctopus task ID.
  result.data.[N].parameters.[N].name
    string    Parameter name.
  result.data.[N].parameters.[N].secret
    boolean    Whether a parameter is private or not.
  result.data.[N].parameters.[N].value
    string    Parameter value.
  result.data.[N].parameters.[N].type
    string    Type.
  result.data.[N].repository
    string    Repository address.
  result.data.[N].branch
    string    Branch name.
  result.data.[N].revision
    string    commitId
  result.data.[N].build_yml_path
    string    YAML path.
  result.data.[N].build_yml_url
    string    YAML address.
  result.data.[N].daily_build_number
    string    Daily build ID.
  result.data.[N].build_record_type.rerun
    boolean    Rerun or not.
  result.data.[N].build_record_type.trigger_type
    string    Trigger type.
  result.data.[N].build_record_type.record_type
    string    Record type.
  result.data.[N].build_record_type.is_rerun
    boolean    Returned or not.
  result.data.[N].trigger_type
    string    Trigger type.
  result.data.[N].scm_type
    string    Code source type.
  result.data.[N].scm_web_url
    string    Code source address.
  result.data.[N].user_id
    string    User ID.
  result.data.[N].build_no
    string    Build number.
  result.data.[N].daily_build_no
    string    Daily build ID.
  result.data.[N].dev_cloud_build_type
    string    Build type.
  error
    string    Returned error message.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "data": [
      {
        "branch": "master",
        "build_duration": 0,
        "build_no": "2",
        "build_record_type": {
          "record_type": "JOB",
          "trigger_type": "MANUAL"
        },
        "build_yml_path": ".cloudbuild/build.yml",
        "build_yml_url": "https://codehub.devcloud.cn-north-7.ulanqab.huawei.com:6823252f543d4915b49892a5fd9f0ec3/APITestCreateMaven02/blob/master/.cloudbuild/build.yml",
        "create_time": "2024-06-26T08:25:09.000+00:00",
        "daily_build_no": "20240626.2",
        "daily_build_number": "20240626.2",
        "dev_cloud_build_type": "branch",
        "display_name": "APITest-getInfo-yCAdLM",
        "duration": 0,
        "execution_id": "j_VCcmey1D",
        "finish_time": "2024-06-26T08:25:26.000+00:00",
        "group_name": "",
        "id": "534488f1-8f08-4e2b-9bbb-9f3f20e0708e",
        "parameters": [
          {
            "name": "codeBranch",
            "secret": false,
            "value": "master"
          }
        ],
        "pending_duration": 0,
        "project_id": "a3270d84-ddc7-4288-b985-f801871b260d",
        "queued_time": "2024-06-26T08:25:09.000+00:00",
        "repository": "https://codehub.devcloud.cn-north-7.ulanqab.huawei.com:6823252f543d4915b49892a5fd9f0ec3/APITestCreateMaven02.git",
        "revision": "",
        "schedule_time": "2024-06-26T08:25:11.000+00:00",
        "scm_type": "codehub",
        "scm_web_url": "https://devcloud.cn-north-7.ulanqab.huawei.com/codehub/2111857371/home",
        "start_time": "2024-06-26T08:25:09.000+00:00",
        "status": "ABORTED",
        "status_code": 8,
        "trigger_name": "testUser",
        "trigger_type": "MANUAL",
        "user_id": "ae22fd035f354cfa8d82a3f1c8940446"
      }
    ],
    "pagination": {
      "limit": 10,
      "page": 0,
      "total": -1
    }
  },
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
