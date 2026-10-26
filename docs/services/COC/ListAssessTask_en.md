# ListAssessTask

Pagination Query Assess Task List.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/assess-tasks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    required    integer    query    Number of entries displayed per page
  --offset
    required    integer    query    Pagination parameters
  --application_id
    optional    string    query    application id
  --assess_status_list
    optional    array<string>    query    assess status list
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListAssessTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListAssessTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "application_id": "value",
    "assess_status_list": [
      "value1"
    ],
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListAssessTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.total
    integer    total task number
  data.result.[N].id
    string    Unique ID
  data.result.[N].application_name
    string    application name
  data.result.[N].application_id
    string    application id
  data.result.[N].status
    string    access task status. 
    no_assessment
    assess_finish
    assess_failed
    assessing
  data.result.[N].reason
    string    reason
  data.result.[N].progress
    integer    access progress
  data.result.[N].score
    number    -
  data.result.[N].assess_report_id
    string    access report ID
  data.result.[N].create_time
    integer    create time
  data.result.[N].last_assess_time
    integer    last assess time
  data.result.[N].last_update_time
    integer    last update time
  data.result.[N].creator
    string    creator id
  data.result.[N].creator_name
    string    creator name
  data.result.[N].operator
    string    operator id
  data.result.[N].operator_name
    string    operator name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "result": [
      {
        "application_id": "649aac904e1324552ce31111",
        "application_name": "COC-CDR",
        "assess_report_id": "ASR202411051051453511e385b1babb047658266007480ed41ce",
        "create_time": 0,
        "creator": "a293d277b3ff46db8af067eec48f1111",
        "creator_name": "COC-CDR",
        "id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
        "last_assess_time": 0,
        "last_update_time": 0,
        "operator": "a293d277b3ff46db8af067eec48f1111",
        "operator_name": "COC-CDR",
        "progress": 100,
        "reason": "No resource exists in the application.",
        "score": 68.89,
        "status": "no_assessment"
      }
    ],
    "total": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
