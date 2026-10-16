# ShowKeystoneMetadataFile

This API is used to query the metadata file of Keystone.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3-ext/auth/OS-FEDERATION/SSO/metadata`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --unsigned
    optional    boolean    header    Indicates whether to sign metadata according to SAML 2.0. The default value of this parameter is false.
```

## Examples

```bash
hcloud IAM ShowKeystoneMetadataFile/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"xml"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
