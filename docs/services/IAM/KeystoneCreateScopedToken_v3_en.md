# KeystoneCreateScopedToken

This API is used to obtain a scoped token through federated identity authentication.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `POST 03 /v3/auth/tokens`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --auth.identity.methods.[N]
    required    array<string>    body    Authentication method. The value of this field is token.
  --auth.identity.token.id
    required    string    body    Unscoped token ID.
  --auth.scope.domain.id
    optional    string    body    Account ID. Either id or name must be specified.
  --auth.scope.domain.name
    optional    string    body    Account name. Either id or name must be specified.
  --auth.scope.project.domain.id
    optional    string    body    Account ID. Either id or name must be specified.
  --auth.scope.project.domain.name
    optional    string    body    Account name. Either id or name must be specified.
  --auth.scope.project.id
    optional    string    body    Project ID. Either id or name must be specified.
  --auth.scope.project.name
    optional    string    body    Project name. Either id or name must be specified.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM KeystoneCreateScopedToken/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM KeystoneCreateScopedToken/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auth": {
      "identity": {
        "methods": [
          {}
        ],
        "token": {
          "id": "MIIatAYJKoZIhvcNAQcCoIIapTCCGqECAQExDTALB..."
        }
      },
      "scope": {
        "domain": {
          "id": "0b95b78b67fa045b38104c12fb...",
          "name": "IAMDomain"
        },
        "project": {
          "domain": {
            "id": "0b95b78b67fa045b38104c12fb...",
            "name": "IAMDomain"
          },
          "id": "0b95b78b67fa045b38104c12fb...",
          "name": "string"
        }
      }
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM KeystoneCreateScopedToken/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  token.methods.[N]
    array<string>    Method for obtaining the token.
  token.expires_at
    string    Time when the token will expire.
  token.catalog.[N].type
    string    Type of the service to which the API belongs.
  token.catalog.[N].id
    string    Service ID.
  token.catalog.[N].name
    string    Service name.
  token.catalog.[N].endpoints.[N].url
    string    Endpoint URL.
  token.catalog.[N].endpoints.[N].region
    string    Region to which the endpoint belongs.
  token.catalog.[N].endpoints.[N].region_id
    string    Region ID.
  token.catalog.[N].endpoints.[N].interface
    string    Visibility of the API. The value "public" indicates that the API is available for public access.
  token.catalog.[N].endpoints.[N].id
    string    Endpoint ID.
  token.domain.name
    string    Account name.
  token.domain.id
    string    Account ID.
  token.project.name
    string    Project name.
  token.project.id
    string    Project ID.
  token.project.domain.name
    string    Account name.
  token.project.domain.id
    string    Account ID.
  token.roles.[N].name
    string    Permission name.
  token.roles.[N].id
    string    Permission ID. The default value is 0, which does not correspond to any permission.
  token.user.domain.name
    string    Account name.
  token.user.domain.id
    string    Account ID.
  token.user.OS-FEDERATION.groups.[N].id
    string    User group ID.
  token.user.OS-FEDERATION.groups.[N].name
    string    User group name.
  token.user.OS-FEDERATION.identity_provider.id
    string    Identity provider ID.
  token.user.OS-FEDERATION.protocol.id
    string    Protocol ID.
  token.user.id
    string    User ID.
  token.user.name
    string    Username.
  token.user.password_expires_at
    string    UTC time when the password will expire. If this parameter is empty, it indicates that the password has unlimited validity.
  token.issued_at
    string    Time when the token was issued.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "token": {
    "catalog": [
      {
        "endpoints": [
          {
            "id": "d2983f677ce14f1e81cbb6a9345a107a",
            "interface": "public",
            "region": "*",
            "region_id": "*",
            "url": "https://iam.cn-north-1.myhwclouds.com/v3"
          }
        ],
        "id": "fd631b3426cb40f0919091d5861d8fea",
        "name": "keystone",
        "type": "identity"
      }
    ],
    "domain": {
      "id": "06aa2260a480cecc0f36c0086bb6cfe0",
      "name": "IAMDomain"
    },
    "expires_at": "2020-02-13T14:21:34.042000Z",
    "issued_at": "2020-02-12T14:21:34.042000Z",
    "methods": [
      "token"
    ],
    "roles": [
      {
        "id": "0",
        "name": "te_admin"
      },
      {
        "id": "0",
        "name": "secu_admin"
      }
    ],
    "user": {
      "OS-FEDERATION": {
        "groups": [
          {
            "id": "06aa2260bb00cecc3f3ac0084a74038f",
            "name": "admin"
          }
        ],
        "identity_provider": {
          "id": "ACME"
        },
        "protocol": {
          "id": "saml"
        }
      },
      "domain": {
        "id": "06aa2260a480cecc0f36c0086bb6cfe0",
        "name": "IAMDomain"
      },
      "id": "LdQTDSC7zmJVIic3yaCbLBXDxPAdDxLg",
      "name": "FederationUser",
      "password_expires_at": ""
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
