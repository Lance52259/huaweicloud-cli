# ExecuteOperateRegion

Activate or deactivate a region.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: {Token Value}" -d "{'active' : {'active' : true|false}}" -X POST "https://{endpoint}/silvan/rest/v1.0/regions/cn-global-1/action"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /silvan/rest/v1.0/regions/{{id}}/action`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English). The default value is en-us.
  --id
    required    string    path    Id of the region in operation, consisting of "" or uppercase and lowercase English characters, numbers, and "-", with a length ranging from 1 to 50
  --active.active
    optional    boolean    body    Indicates whether to activate a region. The value can be true (activate) or false (deactivate).
```

## Examples

```bash
hcloud ManageOneSCHCS ExecuteOperateRegion --cli-profile=profileName --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operate": "success"
}
```

## Common Error Codes

No built-in error code data for this service.
