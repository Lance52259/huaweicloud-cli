# ShowAutoCesAlarm

Query automatic alarm list

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/auto-ces-alarm`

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
  --engine
    optional    string    query    **Description**：
    
    Database engine name.
    
    **Limitations**：
    
    None.
```

## Examples

```bash
hcloud RDS ShowAutoCesAlarm --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "entities": [
    {
      "alarm_id": "al16908078013717jEgojzo8",
      "created_at": 1683339579161,
      "domain_id": "05491c53e680d4e80f60c007evd35fc0",
      "domain_name": "account_name",
      "engine_name": "mysql",
      "id": "cd8fc267492d4efab6a62501d6acf5e1",
      "new_instance_default": true,
      "project_id": "54623db08b174c858ba77002aa7923a3",
      "project_name": "project_name",
      "switch_status": "closed",
      "topic_urn": "urn:smn:xxx:54623db08b174c858ba77002aa7923a3:AUTO_ALARM_NOTIFY_TOPIC_MYSQL_mysql_54623db08b174c858ba77002aa7923a3",
      "updated_at": 1760001523537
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
