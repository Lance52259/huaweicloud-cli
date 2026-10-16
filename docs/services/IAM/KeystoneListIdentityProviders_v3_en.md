# KeystoneListIdentityProviders

This API is used to list all identity providers.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/OS-FEDERATION/identity_providers`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud IAM KeystoneListIdentityProviders/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  identity_providers.[N].sso_type
    string    Identity provider type. virtual_user_sso and iam_user_sso are supported. When an empty string or null is returned, the default type virtual_user_sso is used.
  identity_providers.[N].id
    string    Identity provider ID.
  identity_providers.[N].description
    string    Description of the identity provider.
  identity_providers.[N].enabled
    boolean    Enabling status of the identity provider. true indicates that the identity provider is enabled. false indicates that the identity provider is disabled. The default value is false.
  identity_providers.[N].remote_ids.[N]
    array<string>    List of federated user IDs configured for the identity provider.
  identity_providers.[N].links.self
    string    Identity provider resource link.
  identity_providers.[N].links.protocols
    string    Protocol resource link.
  links.self
    string    Resource link.
  links.previous
    string    Previous resource link.
  links.next
    string    Next resource link.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "identity_providers": [
    {
      "description": "Stores ACME identities.",
      "enabled": true,
      "id": "ACME",
      "links": {
        "protocols": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/identity_providers/ACME/protocols",
        "self": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/identity_providers/ACME"
      },
      "remote_ids": [],
      "sso_type": "iam_user_sso"
    }
  ],
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/identity_providers"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
