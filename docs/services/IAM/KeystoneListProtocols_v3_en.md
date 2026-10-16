# KeystoneListProtocols

This API is used to list all protocols.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/OS-FEDERATION/identity_providers/{{idp_id}}/protocols`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --idp_id
    required    string    path    Identity provider ID.
```

## Examples

```bash
hcloud IAM KeystoneListProtocols/v3 --cli-profile=profileName --idp_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  links.self
    string    Resource link.
  links.previous
    string    Previous resource link.
  links.next
    string    Next resource link.
  protocols.[N].id
    string    Protocol ID.
  protocols.[N].mapping_id
    string    Mapping ID.
  protocols.[N].links.identity_provider
    string    Identity provider resource link.
  protocols.[N].links.self
    string    Resource link.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/protocols"
  },
  "protocols": [
    {
      "id": "saml",
      "links": {
        "identity_provider": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/identity_providers/ACME",
        "self": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/identity_providers/ACME/protocols/saml"
      },
      "mapping_id": "ACME"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
