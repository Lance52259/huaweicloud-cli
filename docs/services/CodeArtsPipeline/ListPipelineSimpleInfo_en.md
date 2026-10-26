# ListPipelineSimpleInfo

API for Obtaining the Pipeline List

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v3/pipelines/list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --creator_ids
    optional    string    body    **Definition:**
    (Optional) Creator ID. If there are multiple values, separate them with commas (,). The number of IDs ranges from 0 to 10.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --executor_ids
    optional    string    body    **Definition:**
    ID of the user who executes the pipeline. (Optional) If there are multiple values, separate them with commas (,). The number of IDs ranges from 0 to 10.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --git_url
    optional    string    body    **Definition:**
    Code repository address. Only CodeArts Repo repositories are supported, for example, **git@codehub.*XXX*.git**.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --limit
    optional    integer    body    **Definition:**
    Number of records of each query.
    **Constraints**:
    N/A
    **Value range**:
    10–50.
    **Default value**:
    **10**.
  --offset
    optional    integer    body    **Definition:**
    Offset where the query starts.
    **Constraints**:
    N/A
    **Value range**:
    The **offset** value must be no less than 0.
    **Default value**:
    N/A
  --outcome
    optional    string    body    **Definition:**
    Pipeline execution result.
    **Constraints**:
    N/A
    **Value range**:
    - **success**: The execution is successful.
    - **error**: The execution failed.
    - **aborted**: The execution is aborted.
    **Default value**:
    N/A
  --pipeline_name
    optional    string    body    **Definition:**
    Pipeline name. Fuzzy match by name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --project_ids
    optional    string    body    **Definition:**
    (Optional) Project ID. If there are multiple project IDs, separate them with commas (,). The number of IDs ranges from 0 to 10. If this parameter is specified, the pipeline list of the corresponding project is obtained. If not, the pipeline list of all projects on which the user has permission is obtained.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --sort_dir
    optional    string    body    **Definition:**
    Sorting method.
    **Constraints**:
    N/A
    **Value range**:
    - **asc**: by sorting field in ascending order.
    - **desc**: by sorting field in descending order. 
    **Default value**:
    N/A
  --sort_key
    optional    string    body    **Definition:**
    (Optional) Field for sorting.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --status
    optional    string    body    **Definition:**
    Pipeline running status.
    **Constraints**:
    N/A
    **Value range**:
    - **waiting**: The pipeline is waiting to begin.
    - **running**: The pipeline is being executed.
    - **verifying**: This pipeline is to be reviewed.
    - **suspending**: The pipeline is suspended.
    - **completed**: The execution is completed.
    **Default value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline ListPipelineSimpleInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListPipelineSimpleInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "creator_ids": "value",
    "executor_ids": "value",
    "git_url": "value",
    "limit": 1,
    "offset": 1,
    "outcome": "value",
    "pipeline_name": "value",
    "project_ids": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ListPipelineSimpleInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  limit
    integer    **Definition:**
    Number of records of each query.
    **Value range**:
    The value is no less than **0**.
  offset
    integer    **Definition:**
    Offset where the query starts.
    **Value range**:
    The value is no less than **0**.
  result
    array    **Definition:**
    Pipeline list.
    **Value range**:
    N/A
  result.create_time
    string    **Definition:**
    Creation time.
    **Value range**:
    N/A
  result.creator_id
    string    **Definition:**
    Pipeline creator ID.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
  result.creator_name
    string    **Definition:**
    Pipeline creator name.
    **Value range**:
    N/A
  result.executor_id
    string    **Definition:**
    ID of the user who executes the pipeline.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
  result.executor_name
    string    **Definition:**
    Name of the user who executes the pipeline.
    **Value range**:
    N/A
  result.pipeline_id
    string    **Definition:**
    Pipeline ID.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
  result.pipeline_name
    string    **Definition:**
    Pipeline name.
    **Value range**:
    N/A
  result.project_id
    string    **Definition:**
    Project ID.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
  result.project_name
    string    **Definition:**
    Project name.
    **Value range**:
    N/A
  result.start_time
    string    **Definition:**
    Start time.
    **Value range**:
    N/A
  result.watched
    string    **Definition:**
    Whether the user favorites the pipeline.
    **Value range**:
    - **true**: The pipeline is favorited.
    - **false**: The pipeline is not favorited.
  total
    integer    **Definition:**
    Total number of items.
    **Value range**:
    The value is no less than **0**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 10,
  "offset": 0,
  "result": [
    {
      "create_time": "2020-10-15 17:12:11",
      "creator_id": "XXX",
      "creator_name": "XXX",
      "executor_id": "XXX",
      "executor_name": "XXX",
      "pipeline_id": "XXX",
      "pipeline_name": "XXX",
      "project_id": "XXX",
      "project_name": "XXX",
      "start_time": "2020-10-16 10:28:16",
      "watched": "true"
    },
    {
      "create_time": "2020-10-15 14:08:11",
      "creator_id": "XXX",
      "creator_name": "XXX",
      "executor_id": "XXX",
      "executor_name": "XXX",
      "pipeline_id": "XXX",
      "pipeline_name": "XXX",
      "project_id": "XXX",
      "project_name": "XXX",
      "start_time": "2020-10-15 15:02:30",
      "watched": "false"
    }
  ],
  "total": 100
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
