# ShowCategoryDetail

Query product category details.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"id": 0,"name": "Home","order": 0,"css": "Home","locale": "en-us"}" -X GET "https://{endpoint}/silvan/rest/v1.0/categories/2"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /silvan/rest/v1.0/categories/{{seq_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --seq_id
    required    integer    path    The sequence ID of the product category
```

## Examples

```bash
hcloud ManageOneSCHCS ShowCategoryDetail --cli-profile=profileName --seq_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "css": "Home",
  "id": 0,
  "locale": "zh-cn",
  "name": "Home",
  "order": 0,
  "seqId": 1454754124512
}
```

## Common Error Codes

No built-in error code data for this service.
