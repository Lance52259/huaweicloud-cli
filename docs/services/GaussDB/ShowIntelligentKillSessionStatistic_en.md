# ShowIntelligentKillSessionStatistic

This API is used to show intelligently killed sessions.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/intelligent-kill-session/statistic`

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
    required    string    query    **Definition**
    
    Node ID, which uniquely identifies a node.
    
    To obtain this value, see [Querying Details of a DB Instance](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlInstanceInfoUnifyStatus.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **no07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
```

## Examples

```bash
hcloud GaussDB ShowIntelligentKillSessionStatistic --cli-profile=profileName --project_id=value --instance_id=value --node_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  statistics.[N].keyword
    string    **Definition**
    
    SQL template keyword of killed sessions.
    
    **Range**
    
    N/A
  statistics.[N].example_sql_text
    string    **Definition**
    
    SQL statement being executed by the first session matched by the SQL template of killed sessions.
    
    **Range**
    
    N/A
  statistics.[N].ids.[N]
    array<integer>    **Definition**
    
    List of session thread IDs matched by the SQL template of killed sessions.
  statistics.[N].count
    integer    **Definition**
    
    Number of sessions matched by the SQL template of killed sessions.
    
    **Range**
    
    ≥ 0
  statistics.[N].total_time
    number    **Definition**
    
    Total execution time (in seconds) of sessions matched by the SQL template of killed sessions.
    
    **Range**
    
    ≥ 0
  statistics.[N].avg_time
    number    **Definition**
    
    Average execution time (in seconds) of sessions matched by the SQL template of killed sessions.
    
    **Range**
    
    ≥ 0
  statistics.[N].max_time
    number    **Definition**
    
    Maximum execution time (in seconds) among all sessions matched by the SQL template of killed sessions.
    
    **Range**
    
    ≥ 0
  statistics.[N].strategy
    string    **Definition**
    
    Killing rule matched by the SQL template of killed sessions.
    
    **Range**
    
    - **top3_time**: The top 3 session groups with the longest execution duration will be killed.
    - **top3_count**: The top 3 session groups with the largest session count will be killed.
    - **top3_avg_time**: The top 3 session groups with the longest average execution duration will be killed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "statistics": [
    {
      "avg_time": 3.8,
      "count": 5,
      "example_sql_text": "SELECT code, (SELECT SLEEP(550)) FROM test.coupons LIMIT 1",
      "ids": [
        1866445,
        1866450,
        1866462,
        1866457,
        1866494
      ],
      "keyword": "SELECT~code~SELECT~SLEEP~FROM~test~coupons~LIMIT",
      "max_time": 5,
      "strategy": "top3_time",
      "total_time": 19
    },
    {
      "avg_time": 2.6666666666666665,
      "count": 3,
      "example_sql_text": "SELECT u.username, o.total_price FROM test.users u JOIN test.orders o ON u.id = o.user_id WHERE (SELECT SLEEP(450)) = 0 LIMIT 1",
      "ids": [
        1866447,
        1866481,
        1866490
      ],
      "keyword": "SELECT~u~username~o~total_price~FROM~test~users~u~JOIN~test~orders~o~ON~u~id~o~user_id~WHERE~SELECT~SLEEP~LIMIT",
      "max_time": 5,
      "strategy": "top3_time",
      "total_time": 8
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
