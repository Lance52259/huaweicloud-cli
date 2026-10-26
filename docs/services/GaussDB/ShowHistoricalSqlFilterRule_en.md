# ShowHistoricalSqlFilterRule

This API is used to query historical SQL throttling rules.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/sql-filter/history-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --node_id
    required    string    query    **Definition**
    
    Node ID, which uniquely identifies a node.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters, starting with a UUID and ending with **no07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --sql_type
    optional    string    query    **Definition**
    
    SQL statements.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - SELECT
    - UPDATE
    - DELETE
    - INSERT
    
    **Default Value**
    
    If this parameter is not specified, SQL throttling rules of all the statements are queried by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowHistoricalSqlFilterRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowHistoricalSqlFilterRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "node_id": "value",
    "sql_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowHistoricalSqlFilterRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sql_filter_rules.[N].instance_id
    string    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  sql_filter_rules.[N].node_id
    string    **Definition**
    
    Node ID.
    
    **Range**
    
    The value is the same as the node ID in the request.
    
    **Default Value**
    
    N/A
  sql_filter_rules.[N].pattern
    string    **Definition**
    
    SQL throttling rule.
    
    **Range**
    
    A rule can consist of up to 128 keywords. The keywords are separated by tildes (~), for example, **select~from~t1**. The rule cannot contain backslashes (\), commas (,), or double tildes (~~). It cannot end with tildes (~).
    
    **Default Value**
    
    N/A
  sql_filter_rules.[N].sql_type
    string    **Definition**
    
    SQL statements.
    
    **Range**
    
    - SELECT
    - UPDATE
    - DELETE
    - INSERT
    
    **Default Value**
    
    N/A
  sql_filter_rules.[N].max_concurrency
    integer    **Definition**
    
    Maximum number of concurrent requests.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  sql_filter_rules.[N].create_at
    integer    **Definition**
    
    Time when a SQL throttling rule was created.
    
    **Range**
    
    0–9223372036854775807
    
    **Default Value**
    
    N/A
  sql_filter_rules.[N].expire_at
    integer    **Definition**
    
    Time when a SQL throttling rule expires.
    
    **Range**
    
    0–9223372036854775807
    
    **Default Value**
    
    N/A
  sql_filter_rules.[N].delete_at
    integer    **Definition**
    
    Time when a SQL throttling rule was deleted.
    
    **Range**
    
    0–9223372036854775807
    
    **Default Value**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sql_filter_rules": [
    {
      "create_at": 1753254294,
      "delete_at": 1753254394,
      "expire_at": 1753254294,
      "instance_id": "af315b8e6aaa41799bd9a31f2de15abcin07",
      "max_concurrency": 0,
      "node_id": "c01a5645eb2c4fb6a9373542f5366e50no07",
      "pattern": "select~from~t1",
      "sql_type": "SELECT"
    },
    {
      "create_at": 1753254294,
      "delete_at": 1753254394,
      "expire_at": 1753254294,
      "instance_id": "af315b8e6aaa41799bd9a31f2de15abcin07",
      "max_concurrency": 1,
      "node_id": "c01a5645eb2c4fb6a9373542f5366e50no07",
      "pattern": "select~from~t2",
      "sql_type": "SELECT"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
