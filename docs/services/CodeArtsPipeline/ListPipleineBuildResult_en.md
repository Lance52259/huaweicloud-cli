# ListPipleineBuildResult

Obtaining the Pipeline Execution Status of a Project

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v3/pipelines/build-result`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --end_date
    required    string    query    End date. The interval between the start date and end date cannot exceed one month. The end date is included in the query result.
  --limit
    required    integer    query    Number of items queried each time
  --offset
    required    integer    query    Indicates the offset from which the query starts. The value of offset is greater than or equal to 0.
  --project_id
    required    string    query    Project ID
  --start_date
    required    string    query    Start date. The interval between the start date and end date cannot exceed one month. The start date is included in the query.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline ListPipleineBuildResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListPipleineBuildResult --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "end_date": "value",
    "limit": 1,
    "offset": 1,
    "project_id": "value",
    "start_date": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ListPipleineBuildResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  build_results
    array    **Definition:**
    Execution status list.
    **Value range**:
    N/A
  build_results.build_id
    string    **Definition:**
    Pipeline execution ID.
    **Value range**:
    N/A
  build_results.elapse_time
    string    **Definition:**
    Running duration, in milliseconds.
    **Value range**:
    N/A
  build_results.end_time
    string    **Definition:**
    Execution end time.
    **Value range**:
    N/A
  build_results.outcome
    string    **Definition:**
    Running result.
    **Value range**:
    - **success**: The execution is successful.
    - **error**: The execution failed.
    - **aborted**: The execution is aborted.
  build_results.pipeline_id
    string    **Definition:**
    Pipeline ID.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
  build_results.pipeline_name
    string    **Definition:**
    Pipeline name.
    **Value range**:
    N/A
  build_results.start_time
    string    **Definition:**
    Execution start time.
    **Value range**:
    N/A
  build_results.status
    string    **Definition:**
    Running status.
    **Value range**:
    - **waiting**: The pipeline is waiting to begin.
    - **running**: The pipeline is being executed.
    - **verifying**: This pipeline is to be reviewed.
    - **suspending**: The pipeline is suspended.
    - **completed**: The execution is completed.
  limit
    integer    **Definition:**
    Number of records of each query.
    **Value range**:
    The value is no less than **0**.
  offset
    integer    **Definition:**
    Offset where the query starts.
    **Value range**:
    The **offset** value must be no less than 0.
  total
    integer    **Definition:**
    Total number of items.
    **Value range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "build_results": [
    {
      "build_id": "78",
      "elapse_time": "1542",
      "end_time": "2020-07-01 00:00:03",
      "outcome": "error",
      "pipeline_id": "414591be22c846e0a4d813ab874293dd",
      "pipeline_name": "pipeline-sdfsdfooo-copytesatest",
      "start_time": "2020-07-01 00:00:01",
      "status": "completed"
    },
    {
      "build_id": "1",
      "elapse_time": "1268",
      "end_time": "2020-07-01 10:07:53",
      "outcome": "success",
      "pipeline_id": "ccf64a1faf9c44d4bdd31a4eacf44f01",
      "pipeline_name": "pipeline-20200701100725",
      "start_time": "2020-07-01 10:07:51",
      "status": "suspending"
    }
  ],
  "limit": 10,
  "offset": 0,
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
