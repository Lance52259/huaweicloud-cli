# KeystoneCreateIdentityProvider

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to register an identity provider.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `PUT /v3/OS-FEDERATION/identity_providers/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    required    string    path    ID of the identity provider to be registered.
  --identity_provider.description
    optional    string    body    Description of the identity provider.
  --identity_provider.enabled
    optional    boolean    body    Enabling status of the identity provider. true indicates that the identity provider is enabled. false indicates that the identity provider is disabled. The default value is false.
  --identity_provider.sso_type
    optional    string    body    Identity provider type. virtual_user_sso and iam_user_sso are supported. The default value is virtual_user_sso.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM KeystoneCreateIdentityProvider/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM KeystoneCreateIdentityProvider/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "identity_provider": {
      "description": "Stores ACME identities.",
      "enabled": true,
      "sso_type": "iam_user_sso"
    }
  },
  "path": {
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM KeystoneCreateIdentityProvider/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  identity_provider.sso_type
    string    Identity provider type. virtual_user_sso and iam_user_sso are supported. When an empty string or null is returned, the default type virtual_user_sso is used.
  identity_provider.id
    string    Identity provider ID.
  identity_provider.description
    string    Description of the identity provider.
  identity_provider.enabled
    boolean    Enabling status of the identity provider. true indicates that the identity provider is enabled. false indicates that the identity provider is disabled. The default value is false.
  identity_provider.remote_ids.[N]
    array<string>    List of federated user IDs configured for the identity provider.
  identity_provider.links.self
    string    Identity provider resource link.
  identity_provider.links.protocols
    string    Protocol resource link.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "identity_provider": {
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
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
