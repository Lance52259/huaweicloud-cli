# ShowIntelligentKillSessionStatistic

query intelligent kill session statistic

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/ops/intelligent-kill-session/statistic`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Description**：
    
    language type.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - en-us
    - zh-cn
    **Default**：
    
    en-us。
  --instance_id
    required    string    path    **Description**：
    
    instance id。
    
    **Limitations**：
    
    None。
  --node_id
    optional    string    query    **Description**：
    
    Node ID.
    
    **Limitations**：
    
    Only Cluster Mode Instance need this parameter.
```

## Examples

```bash
hcloud RDS ShowIntelligentKillSessionStatistic --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "statistics": [
    {
      "advice_concurrency": "5",
      "avg_time": 3.5,
      "count": 4,
      "ids": [
        123,
        124,
        125,
        126
      ],
      "keyword": "SELECT~FROM~table~WHERE~id",
      "max_time": 5,
      "raw_sql_text": "select *from db1",
      "strategy": "top3_count",
      "total_time": 14,
      "type": "kill"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
