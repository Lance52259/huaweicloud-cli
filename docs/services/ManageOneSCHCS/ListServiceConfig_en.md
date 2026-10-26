# ListServiceConfig

Query service configuration information

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -X GET "https://{endpoint}/silvan/rest/v1.0/service-config"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /silvan/rest/v1.0/service-config`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English). The default value is en-us.
  --region_id
    optional    string    query    Query by region Id.
```

## Examples

```bash
hcloud ManageOneSCHCS ListServiceConfig --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configServices": [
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
      "service_name": "moVpcService"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
