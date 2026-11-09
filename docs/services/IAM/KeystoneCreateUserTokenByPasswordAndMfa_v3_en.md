# KeystoneCreateUserTokenByPasswordAndMfa

This API is provided for IAM users to obtain a token through username/password and virtual MFA authentication. To use this API, ensure that virtual MFA-based login protection has been enabled for the IAM user.

 A token is an access credential issued to a user to bear its identity and permissions. When calling the APIs of IAM or other cloud services, you can use this API to obtain a token for authentication.


 The API can be called using both the global endpoint and region-specific endpoints. Tokens obtained by calling this API using the global endpoint can be used for service access in all regions, whereas tokens obtained by calling this API using a region-specific endpoint can be used only in the same region. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

 > - The validity period of a token is 24 hours. Cache the token to prevent frequent API calling.

 > - For details about how to obtain a token using Postman, see [How Do I Obtain a User Token Using Postman?](https://support.huaweicloud.com/en-us/iam_faq/iam_01_034.html)

 > - To obtain a token with Security Administrator permissions, see [IAM FAQs](https://support.huaweicloud.com/en-us/iam_faq/iam_01_0608.html).

- Service: IAM (IAM)
- API Version: v3
- Request: `POST 01 /v3/auth/tokens`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --nocatalog
    optional    string    query    If this parameter is set, no catalog information will be displayed in the response. Any character string set for this parameter indicates that no catalog information will be displayed.
  --auth.identity.methods.[N]
    required    array<string>    body    Authentication method. Options: password and totp.
  --auth.identity.password.user.domain.name
    required    string    body    Name of the account used to create the IAM user.
  --auth.identity.password.user.name
    required    string    body    IAM user name.
  --auth.identity.password.user.password
    required    string    body    Password of the IAM user.
  --auth.identity.totp.user.id
    required    string    body    ID of the IAM user for whom virtual MFA-based login protection has been enabled.
  --auth.identity.totp.user.passcode
    required    string    body    MFA verification code, which can be obtained from the virtual MFA device bound to the IAM user. For details, see [How Do I Obtain MFA Verification Codes?](https://support.huaweicloud.com/en-us/iam_faq/iam_01_0001.html)
  --auth.scope.domain.id
    optional    string    body    Account ID. For details about how to obtain the account ID, see [Obtaining Account, IAM User, Group, IAM user, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --auth.scope.domain.name
    optional    string    body    Account name. For details about how to obtain the account name, see [Obtaining Account, IAM User, Group, IAM user, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --auth.scope.project.id
    optional    string    body    Project ID. For details about how to obtain the project ID, see [Obtaining Account, IAM User, Group, IAM user, Region, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --auth.scope.project.name
    optional    string    body    Project name. For details about how to obtain the project name, see [Obtaining Account, IAM User, Group, IAM user, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM KeystoneCreateUserTokenByPasswordAndMfa/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM KeystoneCreateUserTokenByPasswordAndMfa/v3 --skeleton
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
        "password": {
          "user": {
            "domain": {
              "name": "IAMDomain"
            },
            "name": "IAMUser",
            "password": "IAMPassword"
          }
        },
        "totp": {
          "user": {
            "id": "7116d09f88fa41908676fdd4b039e95b",
            "passcode": "*********"
          }
        }
      },
      "scope": {
        "domain": {
          "id": "d78cbac186b744899480f25bd022f468",
          "name": "IAMDomain"
        },
        "project": {
          "id": "aa2d97d7e62c4b7da3ffdfc11551f878",
          "name": "cn-north-1"
        }
      }
    }
  },
  "query": {
    "nocatalog": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM KeystoneCreateUserTokenByPasswordAndMfa/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "token": {
    "catalog": [],
    "expires_at": "2020-01-04T09:05:22.701000Z",
    "issued_at": "2020-01-03T09:05:22.701000Z",
    "methods": [
      "password",
      "totp"
    ],
    "project": {
      "domain": {
        "id": "d78cbac186b744899480f25bd022f468",
        "name": "IAMDomain"
      },
      "id": "aa2d97d7e62c4b7da3ffdfc11551f878",
      "name": "cn-north-1"
    },
    "roles": [
      {
        "id": "0",
        "name": "te_admin"
      },
      {
        "id": "0",
        "name": "op_gated_OBS_file_protocol"
      },
      {
        "id": "0",
        "name": "op_gated_Video_Campus"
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
### Error response example (HTTP 400)

```json
{
  "error": {
    "code": 400,
    "message": "The request body is invalid",
    "title": "Bad Request"
  }
}
```
### Error response example (HTTP 401)

```json
{
  "error": {
    "code": 401,
    "message": "The username or password is wrong.",
    "title": "Unauthorized"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
