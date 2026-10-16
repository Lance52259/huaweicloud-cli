# ListHtmlTemplate

Query html-template

curl Example:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -X GET "https://{endpoint}/silvan/rest/v1.0/html-templates"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /silvan/rest/v1.0/html-templates`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates the language type. The value can be zh-cn or en-us. If this parameter is not set, information in all languages is returned.
  --service
    optional    string    query    Query by source service name.The value contains 1 to 255 characters. Only letters, digits, underscores (_), hyphens (-), and a single asterisk (*) are allowed.
```

## Examples

```bash
hcloud ManageOneSCHCS ListHtmlTemplate --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "catalogs": [
    {
      "content": "content",
      "content_md5": "d72ea9772f8dd60c9629eccfb8dbb5b1",
      "content_type": "text/html",
      "paths": [
        "",
        "/",
        "/index.html"
      ],
      "region_id": "regionid",
      "render_data": {
        "sdf": "sdf"
      },
      "resource_id": "e5c9831cd3294eeda5ba3dd1a0460921",
      "service": "test5"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
