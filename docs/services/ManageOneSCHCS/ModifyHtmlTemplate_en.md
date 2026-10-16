# ModifyHtmlTemplate

Modify htmlTemplate

curl Example:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"content": "content","content_type": "text/html","service": "test5","paths": ["","/","/index.html"],"render_data":{"sdf":"sdf"},"content_md5": "d72ea9772f8dd60c9629eccfb8dbb5b1", "region_id": "regionid"}" -X PATCH "https://{endpoint}/silvan/rest/v1.0/html-templates/e5c9831cd3294eeda5ba3dd1a0460921"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PATCH /silvan/rest/v1.0/html-templates/{{resource_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_id
    required    string    path    html-template id.the value contains a maximum of 36 characters.
  --content
    required    string    body    Indicates the content of index.html.,with a length ranging from 1 to 65536
  --service
    required    string    body    Indicates the service name.The value is a string of 1 to 255 characters without < or >
  --content_md5
    optional    string    body    Indicates encrypted content, md 5 format content,The value is a string of 0 to 32 characters without < or >
  --content_type
    optional    string    body    Indicates the content type of index.html, composed of characters other than "<" and ">",with a length ranging from 0 to 1024
  --paths.[N]
    optional    array<string>    body    Indicates the array of the path matching index.html, composed of characters other than "<" and ">",with a length ranging from 0 to 1024
  --region_id
    optional    string    body    Indicates the region id of index.html, The value is a string of 0 to 50 characters without < or >
  --render_data.{*}
    optional    string    body    Indicates key pairs storing parameter keys and values in index.html, composed of characters other than "<" and ">",with a length ranging from 0 to 1024
```

## Examples

1. Run `hcloud ManageOneSCHCS ModifyHtmlTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyHtmlTemplate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "content": "value",
    "content_md5": "value",
    "content_type": "value",
    "paths": [
      {}
    ],
    "region_id": "value",
    "render_data": {
      "{*}": "value"
    },
    "service": "value"
  },
  "path": {
    "resource_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyHtmlTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resourceId": "e5c9831cd3294eeda5ba3dd1a0460921"
}
```

## Common Error Codes

No built-in error code data for this service.
