# KeystoneValidateToken

This API can be used by the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to verify the token of an IAM user or used by an IAM user to verify their own token. The administrator can only verify the token of an IAM user created using the account. If the token is valid, the detailed information about the token is returned.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/auth/tokens`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Subject-Token
    required    string    header    Token to be verified.
  --nocatalog
    optional    string    query    If this parameter is set, no catalog information will be displayed in the response. Any character string set for this parameter indicates that no catalog information will be displayed.
```

## Examples

```bash
hcloud IAM KeystoneValidateToken/v3 --cli-profile=profileName --X-Subject-Token=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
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
  token.expires_at
    string    Time when the token will expire.
  token.issued_at
    string    Time when the token was issued.
  token.methods.[N]
    array<string>    Method for obtaining the token.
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
  token.user.name
    string    IAM user name.
  token.user.id
    string    IAM user ID.
  token.user.password_expires_at
    string    UTC time when the password will expire. If this parameter is empty, it indicates that the password has unlimited validity.
  token.user.domain.name
    string    Name of the account used to create the IAM user.
  token.user.domain.id
    string    ID of the account to which the IAM user belongs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "token": {
    "catalog": [
      {
        "endpoints": [
          {
            "id": "33e1cbdd86d34e89a63cf8ad16a5f49f",
            "interface": "public",
            "region": "*",
            "region_id": "*",
            "url": "https://iam.myhuaweicloud.com/v3.0"
          }
        ],
        "id": "100a6a3477f1495286579b819d399e36",
        "name": "iam",
        "type": "iam"
      },
      {
        "endpoints": [
          {
            "id": "29319cf2052d4e94bcf438b55d143832",
            "interface": "public",
            "region": "*",
            "region_id": "*",
            "url": "https://bss.myhuaweicloud.com/v1.0"
          }
        ],
        "id": "c6db69fabbd549908adcb861c7e47ca4",
        "name": "bssv1",
        "type": "bssv1"
      }
    ],
    "domain": {
      "id": "d78cbac186b744899480f25bd022f468",
      "name": "IAMDomain"
    },
    "expires_at": "2020-01-04T09:08:49.965000Z",
    "issued_at": "2020-01-03T09:08:49.965000Z",
    "methods": [
      "password"
    ],
    "roles": [
      {
        "id": "0",
        "name": "te_admin"
      },
      {
        "id": "0",
        "name": "secu_admin"
      },
      {
        "id": "0",
        "name": "te_agency"
      }
    ],
    "user": {
      "domain": {
        "id": "d78cbac186b744899480f25bd022f468",
        "name": "IAMDomain"
      },
      "id": "7116d09f88fa41908676fdd4b039e95b",
      "name": "IAMUser",
      "password_expires_at": ""
    }
  }
}
```
### Error response example (HTTP 404)

```json
{
  "error": {
    "code": 404,
    "message": "X-Subject-Token is invalid in the request",
    "title": "Not Found"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
