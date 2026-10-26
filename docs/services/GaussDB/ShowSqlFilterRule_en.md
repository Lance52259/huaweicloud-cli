# ShowSqlFilterRule

This API is used to query concurrency control rules of SQL statements.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/sql-filter/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --node_id
    required    string    query    Node ID.
  --sql_type
    optional    string    query    SQL statement type. The value can be **SELECT**, **UPDATE**, and **DELETE** (case-insensitive). If this parameter is not specified, concurrency control rules of all types of statements are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowSqlFilterRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowSqlFilterRule --skeleton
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
hcloud GaussDB ShowSqlFilterRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  node_id
    string    Node ID.
  sql_filter_rules.[N].sql_type
    string    SQL statements.
    
    Value:
    - **SELECT**
    - **UPDATE**
    - **DELETE**
  sql_filter_rules.[N].patterns.[N].pattern
    string    **Definition**
    
    SQL throttling rule.
    
    **Range**
    
    A rule can consist of up to 128 keywords. The keywords are separated by tildes (~), for example, **select~from~t1**. The rule cannot contain backslashes (\), commas (,), or double tildes (~~). It cannot end with tildes (~).
  sql_filter_rules.[N].patterns.[N].max_concurrency
    integer    **Definition**
    
    Maximum number of concurrent requests.
    
    **Range**
    
    N/A
  sql_filter_rules.[N].patterns.[N].cur_concurrency
    integer    **Definition**
    
    Current number of concurrent requests.
    
    **Range**
    
    0–4294967296
  sql_filter_rules.[N].patterns.[N].cur_reject
    integer    **Definition**
    
    Current number of interceptions.
    
    **Range**
    
    0–4294967296
  sql_filter_rules.[N].patterns.[N].create_at
    integer    **Definition**
    
    Time when a SQL throttling rule was created.
    
    **Range**
    
    0–9223372036854775807
  sql_filter_rules.[N].patterns.[N].expire_at
    integer    **Definition**
    
    Time when a SQL throttling rule expires.
    
    **Range**
    
    0–9223372036854775807
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "node_id": "c01a5645eb2c4fb6a9373542f5366e50no07",
  "sql_filter_rules": [
    {
      "patterns": [
        {
          "create_at": 1753254394,
          "cur_concurrency": 0,
          "cur_reject": 0,
          "expire_at": 9223372036854775807,
          "max_concurrency": 0,
          "pattern": "select~from~t1"
        },
        {
          "create_at": 1753254394,
          "cur_concurrency": 0,
          "cur_reject": 0,
          "expire_at": 9223372036854775807,
          "max_concurrency": 10,
          "pattern": "select~from~t2~where~id"
        }
      ],
      "sql_type": "SELECT"
    },
    {
      "patterns": [
        {
          "create_at": 1753254394,
          "cur_concurrency": 0,
          "cur_reject": 0,
          "expire_at": 9223372036854775807,
          "max_concurrency": 0,
          "pattern": "update~t1"
        },
        {
          "create_at": 1753254394,
          "cur_concurrency": 0,
          "cur_reject": 0,
          "expire_at": 9223372036854775807,
          "max_concurrency": 10,
          "pattern": "update~t2~where~id"
        }
      ],
      "sql_type": "UPDATE"
    },
    {
      "patterns": [
        {
          "create_at": 1753254394,
          "cur_concurrency": 0,
          "cur_reject": 0,
          "expire_at": 9223372036854775807,
          "max_concurrency": 0,
          "pattern": "delete~from"
        }
      ],
      "sql_type": "DELETE"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
