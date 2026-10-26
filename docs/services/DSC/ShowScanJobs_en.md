# ShowScanJobs

This API is used to query the identification task list.

- Service: DSC (DSC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sdg/scan/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --content
    optional    string    query    Content
  --end_time
    optional    string    query    This parameter is currently unavailable.
  --limit
    optional    integer    query    Page size
  --offset
    optional    integer    query    Page number
  --start_time
    optional    string    query    This parameter is currently unavailable.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DSC ShowScanJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC ShowScanJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "content": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DSC ShowScanJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tasks.[N].id
    string    Task ID
  tasks.[N].name
    string    Task name
  tasks.[N].rule_groups.[N]
    array<string>    Rule group used by a task
  tasks.[N].cycle
    string    Task execution type
  tasks.[N].status
    string    Task status
  tasks.[N].last_run_time
    integer    Last execution time
  tasks.[N].create_time
    integer    Task creation time
  tasks.[N].last_scan_risk
    string    Risk level according to the last identification
  tasks.[N].use_nlp
    boolean    Whether NLP is used for identification
  tasks.[N].open
    boolean    Whether the task is started
  tasks.[N].topic_urn
    string    SMN topic
  tasks.[N].start_time
    integer    Task start time
  total
    integer    Total number of tasks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    {
      "create_time": 1630982438506,
      "cycle": "ONCE",
      "id": "xxxxxxx",
      "last_run_time": 1634612489173,
      "last_scan_risk": "HIGH",
      "name": "ScanDemo",
      "open": true,
      "rule_groups": [
        "PCI"
      ],
      "start_time": 1630983532673,
      "status": "FINISHED",
      "topic_urn": "",
      "use_nlp": false
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
