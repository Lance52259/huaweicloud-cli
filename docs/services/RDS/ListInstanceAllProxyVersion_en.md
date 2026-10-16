# ListInstanceAllProxyVersion

Obtain the engine version information of proxy nodes under an instance for version upgrade determination.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/proxy/engine-version`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Description**：
    
    Language type.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - en-us
    - zh-cn
    **Default**：
    
    en-us。
  --instance_id
    required    string    path    **Description**：
    
    Instance ID, which is the unique identifier of an instance.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
```

## Examples

```bash
hcloud RDS ListInstanceAllProxyVersion --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "proxy_engine_version_infos": [
    {
      "current_engine_version": "2.25.03.000",
      "proxy_id": "xb650a108f034e83b24486fd1ff7be2fpo01",
      "risks": [
        {
          "engine_name": "mysqlproxy",
          "engine_version": "2.25.03.000",
          "guidance": "https://support.huaweicloud.com/xxx",
          "influence": "It is recommended to perform the upgrade during off-peak business hours and ensure that your application has an automatic reconnection mechanism.",
          "instance_id": "xb650a108f034e83b24486fd1ff7be2fpo01",
          "level": 1,
          "service_impact_duration": "less than 10s under normal service load.",
          "suggest": "The database proxy of an earlier version may cause xxx in specific scenarios.",
          "upgrade_duration": "Upgrade takes approximately 10 minutes"
        }
      ],
      "target_engine_version": "2.26.03.000",
      "upgrade_flag": true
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
