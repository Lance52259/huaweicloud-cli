# ShowTokenWithIdP

Exchange the token based on the SAML response.

call the sample for curl:
```
curl -v -H "Content-Type:Content-Type:application/x-www-form-urlencoded" -d 'SAMLResponse=test' -X POST "https://ip:port/mo/api/unisso/v1/idt/tokens?idp-id=XXX"
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /mo/api/unisso/v1/idt/tokens`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --idp-id
    required    string    query    Idp Id.
  --SamlResponse
    required    string    body    -
```

## Examples

```bash
hcloud ManageOneOCHCS ShowTokenWithIdP --cli-profile=profileName --idp-id=value --SamlResponse=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
