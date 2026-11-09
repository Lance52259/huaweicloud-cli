# KeystoneCreateAgencyToken

This API is used to obtain an agency token.

 For example, after a trust relationship is established between A and B, A is the delegating party and B is the delegated party. Then B can use this API to obtain an agency token. The obtained agency token can only be used to manage the resources that account B is delegated to manage. If account B needs to manage their own resources, account B needs to obtain a user token.


 A token is an access credential issued to a user to bear its identity and permissions. When calling the APIs of IAM or other cloud services, you can use this API to obtain a token for authentication.


 The API can be called using both the global endpoint and region-specific endpoints. Tokens obtained by calling this API using the global endpoint can be used for service access in all regions, whereas tokens obtained by calling this API using a region-specific endpoint can be used only in the same region. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).


 > - The validity period of a token is 24 hours. Cache the token to prevent frequent API calling.

- Service: IAM (IAM)
- API Version: v3
- Request: `POST 02 /v3/auth/tokens`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --nocatalog
    optional    string    query    If this parameter is set, no catalog information will be displayed in the response. Any character string set for this parameter indicates that no catalog information will be displayed.
  --auth.identity.assume_role.agency_name
    required    string    body    Name of the agency created by account A.
  --auth.identity.methods.[N]
    required    array<string>    body    Method for obtaining the token. Set this parameter to assume_role.
  --auth.identity.assume_role.domain_id
    optional    string    body    Account ID of delegating party A. Either domain_id or domain_name must be set.
  --auth.identity.assume_role.domain_name
    optional    string    body    Account name of delegating party A. Either domain_id or domain_name must be set.
  --auth.scope.domain.id
    optional    string    body    Account ID of delegating party A. For details about how to obtain the account ID, see [Obtaining Account, IAM User, Group, Project, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --auth.scope.domain.name
    optional    string    body    Account name of delegating party A. For details about how to obtain the account name, see [Obtaining Account, IAM User, Group, Project, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --auth.scope.project.id
    optional    string    body    Project ID of delegating party A. For details about how to obtain the project ID, see [Obtaining Account, IAM User, Group, Project, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --auth.scope.project.name
    optional    string    body    Project name of delegating party A. For details about how to obtain the project name, see [Obtaining Account, IAM User, Group, Project, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM KeystoneCreateAgencyToken/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM KeystoneCreateAgencyToken/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auth": {
      "identity": {
        "assume_role": {
          "agency_name": "IAMAgency",
          "domain_id": "1331e5cff2a74d76b03da1225910e31d",
          "domain_name": "IAMDomainA"
        },
        "methods": [
          {}
        ]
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
hcloud IAM KeystoneCreateAgencyToken/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  token.methods.[N]
    array<string>    Method for obtaining the token.
  token.expires_at
    string    Time when the token will expire.
  token.issued_at
    string    Time when the token was issued.
  token.assumed_by.user.name
    string    IAM user name.
  token.assumed_by.user.id
    string    IAM user ID.
  token.assumed_by.user.domain.name
    string    Account name of delegated party B.
  token.assumed_by.user.domain.id
    string    Account ID of delegated party B.
  token.assumed_by.user.password_expires_at
    string    UTC time when the password of the IAM user will expire. If this parameter is empty, it indicates that the password has unlimited validity.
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
    string    Account name of delegating party A.
  token.domain.id
    string    Account ID of delegating party A.
  token.project.name
    string    Project name of delegating party A.
  token.project.id
    string    Project ID of delegating party A.
  token.project.domain.name
    string    Account name of delegating party A.
  token.project.domain.id
    string    Account ID of delegating party A.
  token.roles.[N].name
    string    Permission name.
  token.roles.[N].id
    string    Permission ID. The default value is 0, which does not correspond to any permission.
  token.user.name
    string    Account name or agency name of delegating party A.
  token.user.id
    string    Agency ID.
  token.user.domain.id
    string    Account ID of delegating party A.
  token.user.domain.name
    string    Account name of delegating party A.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "token": {
    "assumed_by": {
      "user": {
        "domain": {
          "id": "a2cd82a33fb043dc9304bf72a0f38f00",
          "name": "IAMDomainB"
        },
        "id": "0760a0bdee8026601f44c006524b17a9",
        "name": "IAMUserB",
        "password_expires_at": ""
      }
    },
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
      }
    ],
    "domain": {
      "id": "d78cbac186b744899480f25bd022f468",
      "name": "IAMDomainA"
    },
    "expires_at": "2020-01-05T05:05:17.429000Z",
    "issued_at": "2020-01-04T05:05:17.429000Z",
    "methods": [
      "assume_role"
    ],
    "roles": [
      {
        "id": "0",
        "name": "op_gated_eip_ipv6"
      },
      {
        "id": "0",
        "name": "op_gated_rds_mcs"
      }
    ],
    "user": {
      "domain": {
        "id": "d78cbac186b744899480f25bd022f468",
        "name": "IAMDomainA"
      },
      "id": "0760a9e2a60026664f1fc0031f9f205e",
      "name": "IAMDomainA/IAMAgency"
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
    "message": "The X-Auth-Token is invalid!",
    "title": "Unauthorized"
  }
}
```
### Error response example (HTTP 403)

```json
{
  "error": {
    "code": 403,
    "message": "You have no right to do this action",
    "title": "Forbidden"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
