# ShowAutoSqlLimitingLog

This API is used to query auto throttling records.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/auto-sql-limiting/log`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
    
    To obtain this value, see [Querying DB Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --node_id
    required    string    path    **Definition**
    
    Node ID.
    
    To obtain this value, see [Querying Details of a DB Instance](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlInstanceInfoUnifyStatus.html).
    
    **Constraints**
    
    The node role must be the primary node.
    
    **Range**
    
    The value contains 36 characters, starting with a UUID and ending with **no07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
```

## Examples

```bash
hcloud GaussDB ShowAutoSqlLimitingLog --cli-profile=profileName --project_id=value --instance_id=value --node_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  logs.[N].node_id
    string    **Definition**
    
    Node ID.
    
    **Range**
    
    The value contains 36 characters, starting with a UUID and ending with **no07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  logs.[N].pattern
    string    **Definition**
    
    SQL throttling rule.
    
    **Range**
    
    A rule can consist of up to 128 keywords. The keywords are separated by tildes (~), for example, **select~from~t1**. The rule cannot contain backslashes (\), commas (,), or double tildes (~~). It cannot end with tildes (~).
    
    **Default Value**
    
    N/A
  logs.[N].sql_type
    string    **Definition**
    
    SQL statements.
    
    **Range**
    
    SELECT
    
    **Default Value**
    
    N/A
  logs.[N].max_concurrency
    integer    **Definition**
    
    Maximum number of concurrent requests.
    
    **Range**
    
    0–1000000000
    
    **Default Value**
    
    N/A
  logs.[N].create_at
    integer    **Definition**
    
    Timestamp when throttling starts.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  logs.[N].expire_at
    integer    **Definition**
    
    Timestamp when throttling expires.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "logs": [
    {
      "create_at": 1760154476000,
      "expite_at": 1760154536000,
      "max_concurreny": 10,
      "node_id": "a4e0f43f6ee2459fa3ac27474cb5991cno07",
      "pattern": "SELECT~SLEEP~LIMIT",
      "sql_type": "SELECT"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
