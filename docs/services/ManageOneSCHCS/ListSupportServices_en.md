# ListSupportServices

Query the types of resources that can be metered.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/metering/v3.0/support-services`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Language information.
  --locale
    required    string    query    Language displayed on the GUI. The value can be zh_CN (Chinese) or en_US (English).
```

## Examples

```bash
hcloud ManageOneSCHCS ListSupportServices --cli-profile=profileName --locale=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resourceTypeInfos": [
    {
      "resourceType": "hws.service.type.vm",
      "resourceTypeName": "ECS"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
