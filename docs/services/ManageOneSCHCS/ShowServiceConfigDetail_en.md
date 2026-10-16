# ShowServiceConfigDetail

Query details about an service configuration

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -X GET "https://{endpoint}/silvan/rest/v1.0/service-config/{service_name}"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /silvan/rest/v1.0/service-config/{{service_name}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English). The default value is en-us.
  --service_name
    required    string    path    Indicates the service name,this parameter corresponds to the name parameter in the service table.The value is a string of 1 to 255 characters without < or >
  --region_id
    optional    string    query    region Id.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowServiceConfigDetail --cli-profile=profileName --service_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "config": {
    "auth_ignore_paths_regex": "",
    "csrf_methods": [
      "POST",
      "PUT",
      "DELETE",
      "PATCH"
    ],
    "maintenance_service": [
      "vpc"
    ],
    "session_touch_ignore": "",
    "support_regions": [
      "beta-xen"
    ],
    "token_ignore_paths_regex": ""
  },
  "service_name": "vpc"
}
```

## Common Error Codes

No built-in error code data for this service.
