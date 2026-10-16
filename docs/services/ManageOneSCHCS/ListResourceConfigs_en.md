# ListResourceConfigs

Query application resource relationships.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/application/v3.0/applications/resource-config`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    string    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 100. The default value is 10.
  --resource_type
    optional    string    query    Indicates the resource type newly added in application(can be search by /rest/application/v3.0/resource-configs).
  --start
    optional    string    query    Indicates the start position for the pagination query.The default value is 0.
```

## Examples

```bash
hcloud ManageOneSCHCS ListResourceConfigs --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources_configs": [
    {
      "cmdb_url": "",
      "extend_params": "",
      "order": 1,
      "params": "{\"CLOUD_ORACLE\":{\"redirect_url\":\"xxxxx\",\"type_en\":\"oracle\",\"type_ch\":\"oracle database\",\"type_order\":1,\"property\":[{\"key\":\"id\",\"key_en\":\"id\",\"key_ch\":\"id\",\"isShow\":true,\"width\":\"20%\"},{\"key\":\"name\",\"key_en\":\"name\",\"key_ch\":\"name\",\"isShow\":true,\"width\":\"20%\"},{\"key\":\"manageIp\",\"key_en\":\"Manage IP\",\"key_ch\":\"management IP\",\"isShow\":true,\"width\":\"20%\"},{\"key\":\"vdcId\",\"key_en\":\"VDC\",\"key_ch\":\"VDC\",\"isShow\":true,\"width\":\"20%\"}]}}",
      "resource_type": "CLOUD_ORACLE",
      "show": true
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "msg": "Error cause"
}
```

## Common Error Codes

No built-in error code data for this service.
