# ExportSlowSqlList

This API is used to export slow SQL statements based on node information.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/slow-sql-list/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --end_time
    required    integer    body    **Definition**
    End date.
    **Constraints**
    The value is a 13-digit UNIX timestamp, in milliseconds. The time zone is UTC.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --instance_id
    required    string    body    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --node_ids.[N]
    required    array<string>    body    **Definition**:
    Node ID.
    **Constraints**:
    The value cannot be left blank.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --start_time
    required    integer    body    **Definition**
    Start date.
    **Constraints**
    The value is a 13-digit UNIX timestamp, in milliseconds. The time zone is UTC.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --threshold
    required    integer    body    **Definition**:
    Slow SQL threshold, in seconds.
    **Constraints**:
    N/A
    **Range**:
    1–99
    **Default Value**:
    N/A
  --multi_queries.[N].condition
    optional    string    body    **Definition**:
    Combined condition.
    **Constraints**:
    N/A
    **Range**:
    The value can only be and, or, AND or OR.
    **Default Value**:
    N/A
  --multi_queries.[N].is_fuzzy
    optional    boolean    body    **Definition**:
    Set of multiple search criteria.
    **Constraints**:
    The value can only be true for fuzzy query.
    **Range**:
    - true：fuzzy search
    - false：exact match
    
    **Default Value**:
    true
  --multi_queries.[N].name
    optional    string    body    **Definition**：
    Name of the field to be queried.
    **Constraints**：
    Only the character string query is supported.
    **Range**：
    1 to 128 characters, including letters (case-sensitive), digits, and underscores (_)
    **Default Value**：
    N/A
  --multi_queries.[N].values.[N]
    optional    array<string>    body    **Definition**:
    Set of multiple search criteria. The value is a list of 1 to 5 characters.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --sql_id
    optional    string    body    **Definition**:
    ID of a slow SQL statement. You can filter slow SQL statements by SQL ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ExportSlowSqlList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ExportSlowSqlList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": 1699241325310,
    "instance_id": "4a0d8bce30f84a73adebb1dea294ab9cin14",
    "multi_queries": [
      {
        "condition": "AND",
        "is_fuzzy": true,
        "name": "query",
        "values": [
          {}
        ]
      }
    ],
    "node_ids": [
      {}
    ],
    "sql_id": "",
    "start_time": 1699195882188,
    "threshold": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ExportSlowSqlList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
