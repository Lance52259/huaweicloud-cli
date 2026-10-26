# DeletePipelineTemplate

Delete Pipeline Template

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `DELETE /v5/{{tenant_id}}/api/pipeline-templates/{{template_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --template_id
    required    string    path    Template ID
  --tenant_id
    required    string    path    Tenant ID
```

## Examples

```bash
hcloud CodeArtsPipeline DeletePipelineTemplate --cli-profile=profileName --template_id=value --tenant_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "templateId": "8178e40e7525419596a2c02e0c12e690"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
