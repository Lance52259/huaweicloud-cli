# KeystoneCreateProtocol

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to register a protocol, that is, to associate a protocol with an identity provider.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `PUT /v3/OS-FEDERATION/identity_providers/{{idp_id}}/protocols/{{protocol_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --idp_id
    required    string    path    Identity provider ID.
  --protocol_id
    required    string    path    ID of the protocol to be registered.
  --protocol.mapping_id
    optional    string    body    Mapping ID. This parameter is required only if the identity provider type is iam_user_sso.
```

## Examples

```bash
hcloud IAM KeystoneCreateProtocol/v3 --cli-profile=profileName --idp_id=value --protocol_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  protocol.id
    string    Protocol ID.
  protocol.mapping_id
    string    Mapping ID.
  protocol.links.identity_provider
    string    Identity provider resource link.
  protocol.links.self
    string    Resource link.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "protocol": {
    "id": "saml",
    "links": {
      "identity_provider": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/identity_providers/ACME",
      "self": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/identity_providers/ACME/protocols/saml"
    },
    "mapping_id": "ACME"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
