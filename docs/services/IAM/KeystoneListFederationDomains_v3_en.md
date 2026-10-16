# KeystoneListFederationDomains

This API is used to list the accounts whose resources are accessible to federated users.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

 >- The API [Querying Account Information Accessible to an IAM User](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=IAM&api=KeystoneQueryAccessibleDomainDetailsToUser) is recommended because it can return the same response.

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/OS-FEDERATION/domains`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud IAM KeystoneListFederationDomains/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  domains.[N].enabled
    boolean    Indicates whether an account is enabled. true (default value) indicates that the account is enabled. false indicates that the account is disabled.
  domains.[N].id
    string    Account ID.
  domains.[N].name
    string    Account name.
  domains.[N].links.self
    string    Resource link.
  domains.[N].description
    string    Description of the account.
  links.self
    string    Resource link.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domains": [
    {
      "description": "",
      "enabled": true,
      "id": "d78cbac186b744899480f25bd022f468",
      "links": {
        "self": "https://iam.myhuaweicloud.com/v3/domains/d78cbac186b744899480f25bd022f468"
      },
      "name": "IAMDomain"
    }
  ],
  "links": {
    "self": "https://iam.myhuaweicloud.com/v3/OS-FEDERATION/domains"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
