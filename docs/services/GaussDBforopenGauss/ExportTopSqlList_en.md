# ExportTopSqlList

This API is used to export top SQL statements by instance ID.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/top-sql-list/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
    required    integer    body    **Definition**:
    End time.
    **Constraints**:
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
    IDs of selected instance nodes.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --start_time
    required    integer    body    **Definition**:
    Start time.
    **Constraints**:
    The value is a 13-digit UNIX timestamp, in milliseconds. The time zone is UTC.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --db_name
    optional    string    body    **Definition**:
    Name of the database where a top SQL statement is executed.
    **Constraints**:
    This parameter is displayed only when the DB engine version is 8.200 or later.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --end_time_utc
    optional    string    body    **Definition**:
    End time.
    **Constraints**:
    UTC time.
    **Range**:
    N/A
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
    ID of a normalized top SQL statement.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --sql_text
    optional    string    body    **Definition**:
    Text of top SQL statements.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --start_time_utc
    optional    string    body    **Definition**:
    Start time.
    **Constraints**:
    UTC time.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --support_system
    optional    boolean    body    **Definition**:
    Whether to display system users.
    **Constraints**:
    N/A
    **Range**:
    - true：System users are displayed.
    - false：System users are not displayed.
    
    **Default Value**:
    N/A
  --user_name
    optional    string    body    **Definition**:
    Name of the user who executed a top SQL statement.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. Run `hcloud GaussDBforopenGauss ExportTopSqlList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ExportTopSqlList --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "db_name": "value",
    "end_time": 1,
    "end_time_utc": "value",
    "instance_id": "value",
    "multi_queries": [
      {
        "condition": "value",
        "is_fuzzy": true,
        "name": "value",
        "values": [
          {}
        ]
      }
    ],
    "node_ids": [
      {}
    ],
    "sql_id": "value",
    "sql_text": "value",
    "start_time": 1,
    "start_time_utc": "value",
    "support_system": true,
    "user_name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ExportTopSqlList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
