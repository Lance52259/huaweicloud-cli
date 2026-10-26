# ShowFederationTokenWithIdP

Exchange the token based on the SAML response.

call the sample for curl:
```
curl -v -H "Content-Type:Content-Type:application/x-www-form-urlencoded" -H "X-Idp-Id:test" -d 'SAMLResponse=test' -X POST https://ip:port/mo/api/unisso/v1/idt/federation-tokens
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /mo/api/unisso/v1/idt/federation-tokens`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Idp-Id
    required    string    header    Idp Id.
  --SamlResponse
    required    string    body    -
```

## Examples

```bash
hcloud ManageOneOCHCS ShowFederationTokenWithIdP --cli-profile=profileName --X-Idp-Id=value --SamlResponse=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
