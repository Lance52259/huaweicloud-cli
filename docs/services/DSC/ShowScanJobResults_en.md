# ShowScanJobResults

This API is used to query the result of a specified identification task.

- Service: DSC (DSC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sdg/scan/job/{{job_id}}/results`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_id
    required    string    path    Task ID
  --end_time
    optional    string    query    End time (This parameter is currently unavailable)
  --limit
    optional    integer    query    Page size
  --offset
    optional    integer    query    Page number
  --start_time
    optional    string    query    Starting time (This parameter is currently unavailable)
  --type
    optional    string    query    Asset type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DSC ShowScanJobResults --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC ShowScanJobResults --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DSC ShowScanJobResults --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID
  job_name
    string    Task name
  type
    string    Asset type
  db_scan_result.total
    integer    Total number of results
  db_scan_result.db_scan_results.[N].task_id
    string    Task ID
  db_scan_result.db_scan_results.[N].db_name
    string    Database name
  db_scan_result.db_scan_results.[N].table_id
    string    Table ID
  db_scan_result.db_scan_results.[N].table_name
    string    Table name
  db_scan_result.db_scan_results.[N].risk_level
    integer    Risk level
  db_scan_result.db_scan_results.[N].sensitive_data_type.[N]
    array<string>    Matched rules
  db_scan_result.db_scan_results.[N].match_info.[N].column_name
    string    Column name
  db_scan_result.db_scan_results.[N].match_info.[N].rule_name
    string    Name of the matched rule
  db_scan_result.db_scan_results.[N].match_info.[N].rule_id
    string    ID of the matched rule
  db_scan_result.db_scan_results.[N].match_info.[N].rule_risk_level
    integer    Risk level of the matched rule
  db_scan_result.db_scan_results.[N].match_info.[N].column_line.[N]
    array<integer>    Columns of risk data
  obs_scan_result.total
    integer    Total number of results
  obs_scan_result.db_scan_results.[N].task_id
    string    Task ID
  obs_scan_result.db_scan_results.[N].bucket_id
    string    OBS bucket ID
  obs_scan_result.db_scan_results.[N].bucket_name
    string    OBS bucket name
  obs_scan_result.db_scan_results.[N].file_path
    string    Directory
  obs_scan_result.db_scan_results.[N].file_name
    string    File name
  obs_scan_result.db_scan_results.[N].md5
    string    File MD5
  obs_scan_result.db_scan_results.[N].risk_level
    integer    Risk level
  obs_scan_result.db_scan_results.[N].sensitive_data_type.[N]
    array<string>    Sensitive data types
  es_scan_result.total
    integer    Total number of results
  es_scan_result.db_scan_results.[N].task_id
    string    Task ID
  es_scan_result.db_scan_results.[N].index_name
    string    Index name
  es_scan_result.db_scan_results.[N].type_id
    string    Type ID
  es_scan_result.db_scan_results.[N].type_name
    string    Type name
  es_scan_result.db_scan_results.[N].risk_level
    integer    Risk level
  es_scan_result.db_scan_results.[N].sensitive_data_type.[N]
    array<string>    Sensitive data type
  es_scan_result.db_scan_results.[N].match_info.[N].field_name
    string    Data field name
  es_scan_result.db_scan_results.[N].match_info.[N].rule_name
    string    Rule name
  es_scan_result.db_scan_results.[N].match_info.[N].rule_id
    string    Rule ID
  es_scan_result.db_scan_results.[N].match_info.[N].rule_risk_level
    integer    Risk level of the matched rule
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "db_scan_result": {
    "db_scan_results": [
      {
        "db_name": "xxxxxx",
        "match_info": [
          {
            "column_line": [
              1,
              3
            ],
            "column_name": "phone",
            "rule_id": "xxxxxx",
            "rule_name": "xxxxxx",
            "rule_risk_level": 6
          },
          {
            "column_line": [
              1,
              3
            ],
            "column_name": "email",
            "rule_id": "xxxxxx",
            "rule_name": "xxxxxx",
            "rule_risk_level": 1
          }
        ],
        "risk_level": 6,
        "sensitive_data_type": [
          "xxxxxx",
          "xxxxxx"
        ],
        "table_id": "xxxxxx",
        "table_name": "student",
        "task_id": "xxxxxx"
      }
    ],
    "total": 1
  },
  "es_scan_result": null,
  "job_id": "xxxxxx",
  "job_name": "xxxxxx",
  "obs_scan_result": null,
  "type": "DATABASE"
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
