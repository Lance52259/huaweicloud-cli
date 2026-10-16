# ModifyCategory

Modify product category information.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"id": 0,"name": "Home","order": 0,"css": "Home","locale": "en-us"}" -X PUT "https://{endpoint}/silvan/rest/v1.0/categories/2"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /silvan/rest/v1.0/categories/{{seq_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --seq_id
    required    integer    path    The sequence ID of the product category
  --css
    required    string    body    The CSS of the product category, The value is a string of 1 to 100 characters without < or > or ' or "
  --id
    required    integer    body    The product category ID
  --locale
    required    string    body    The language of the product category, Chinese is "zh-cn", English is "en-us"
  --name
    required    string    body    The product category name, The value is a string of 1 to 100 characters without < or > or ' or "
  --order
    required    integer    body    The order in which product categories are arranged
```

## Examples

1. Run `hcloud ManageOneSCHCS ModifyCategory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyCategory --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "css": "value",
    "id": 1,
    "locale": "value",
    "name": "value",
    "order": 1
  },
  "path": {
    "seq_id": 1
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyCategory --cli-profile=profileName --cli-jsonInput=request.json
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
