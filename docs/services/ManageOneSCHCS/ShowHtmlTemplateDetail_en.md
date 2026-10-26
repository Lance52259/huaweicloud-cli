# ShowHtmlTemplateDetail

Querying html template Details

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx"-X GET "https://{endpoint}/silvan/rest/v1.0/html-templates/e5c9831cd3294eeda5ba3dd1a0460921"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /silvan/rest/v1.0/html-templates/{{resource_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_id
    required    string    path    The sequence ID of the product html-templat. the value contains a maximum of 36 characters.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowHtmlTemplateDetail --cli-profile=profileName --resource_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "content": "content",
  "content_md5": "d72ea9772f8dd60c9629eccfb8dbb5b1",
  "content_type": "text/html",
  "paths": [
    "",
    "index.html"
  ],
  "region_id": "region_id",
  "render_data": {
    "sdf": "sdf"
  },
  "resourceId": "e5c9831cd3294eeda5ba3dd1a0460921",
  "service": "test5"
}
```

## Common Error Codes

No built-in error code data for this service.
