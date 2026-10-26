# DeleteCategory

Delete product categories.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -X DELETE "https://{endpoint}/silvan/rest/v1.0/categories/{seqId}"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `DELETE /silvan/rest/v1.0/categories/{{seq_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --seq_id
    required    integer    path    The sequence ID of the product category
```

## Examples

```bash
hcloud ManageOneSCHCS DeleteCategory --cli-profile=profileName --seq_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operate": "success"
}
```

## Common Error Codes

No built-in error code data for this service.
