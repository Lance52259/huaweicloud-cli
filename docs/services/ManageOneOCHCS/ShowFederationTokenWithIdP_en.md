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

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
