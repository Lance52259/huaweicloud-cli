# ShowSpMetadata

Query meta data.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X GET "https://{endpoint}/mounisso/v1/sp/metadata/{idpId}"
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /mounisso/v1/sp/metadata/{{idpId}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --idpId
    required    string    path    Idp name.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowSpMetadata --cli-profile=profileName --idpId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
