# ListSqlBlack

Query SQL blacklist

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/databases/{{logic_db_name}}/sql-black-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Parameter Explanation.**：
    
    Instance ID, this parameter serves as the unique identifier for the instance.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    It can only consist of English letters and numbers, with the suffix "in09" and a total length of 36 characters.
    
    **Default Value**：
    
    Not applicable.
  --logic_db_name
    required    string    path    **Parameter Explanation.**：
    
    Name of the logic library.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Not applicable.
    
    **Default Value**：
    
    Not applicable.
```

## Examples

```bash
hcloud DDM ListSqlBlack --cli-profile=profileName --project_id=value --instance_id=value --logic_db_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sql_black_list_full_check
    string    **Parameter Explanation.**：
    
    Full-match SQL blacklist.
    
    **Parameter Range**：
    
    Not applicable.
  sql_black_list_prefix_check
    string    **Parameter Explanation.**：
    
    Prefix matching for SQL blacklist.
    
    **Parameter Range**：
    
    Not applicable.
  sql_black_list_regex_check
    string    **Parameter Explanation.**：
    
    Regular expression matching of SQL blacklist.
    
    **Parameter Range**：
    
    Not applicable.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sql_black_list_full_check": "",
  "sql_black_list_prefix_check": "select",
  "sql_black_list_regex_check": ""
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200412",
  "error_msg": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
