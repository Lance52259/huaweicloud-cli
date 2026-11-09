# CreateTemporaryAccessKeyByAgency

This API is used to obtain a temporary access key and securityToken by using an agency.

 A temporary access key and securityToken are issued by the system to IAM users, and can be valid for 15 minutes to 24 hours. The temporary access key and securityToken follow the principle of least privilege. A temporary access key must be used together with a securityToken, and the x-security-token field must be included in the request header. For more information, see [API Request Signing Guide](https://support.huaweicloud.com/en-us/devg-apisign/api-sign-provide.html).


 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `POST 01 /v3.0/OS-CREDENTIAL/securitytokens`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --auth.identity.assume_role.agency_name
    required    string    body    Agency name.
  --auth.identity.methods.[N]
    required    array<string>    body    Authentication method. Set this parameter to ["assume_role"].
  --auth.identity.assume_role.domain_id
    optional    string    body    Account ID of the delegating party. Either domain_id or domain_name must be set.
  --auth.identity.assume_role.domain_name
    optional    string    body    Account name of the delegating party. Either domain_id or domain_name must be set.
  --auth.identity.assume_role.duration_seconds
    optional    integer    body    Validity period (in seconds) of the AK/SK and securityToken. The value ranges from 15 minutes to 24 hours. The default value is 15 minutes.
  --auth.identity.assume_role.session_user.name
    optional    string    body    Enterprise user name of the delegating party. The username must be 5 to 32 characters long and start with a letter. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --auth.identity.policy.Statement.[N].Action.[N]
    optional    array<string>    body    Specific operation permission on a resource.
     > - The value format is "Service name:Resource type:Operation", for example, vpc:ports:create.
    
     > - Service name: indicates the product name, such as ecs, evs, or vpc. Only lowercase letters are allowed.
     Resource types and operations are not case-sensitive. You can use an asterisk (*) to represent all operations.
  --auth.identity.policy.Statement.[N].Condition.{*}.{*}.[N]
    optional    array<string>    body    -
  --auth.identity.policy.Statement.[N].Effect
    optional    string    body    Effect of the permission. The value can be Allow or Deny. If both Allow and Deny statements are found in a policy, the authentication starts from the Deny statements.
  --auth.identity.policy.Statement.[N].Resource.[N]
    optional    array<string>    body    Cloud resource.
     > - Format: <service-name>:<region>:<account-id>:<resource-type>:<resource-path>. Asterisks are allowed. For example, "obs:*:*:bucket:*".
    
     > - The region segment can be * or a region accessible to the user. The specified resource must belong to the corresponding service that actually exists.
  --auth.identity.policy.Version
    optional    string    body    Policy version. When creating a custom policy, set this parameter to 1.1.
     > - 1.0: System-defined role. Only a limited number of service-level roles are provided for authorization.
     > - 1.1: Policy. A policy defines the permissions required to perform operations on a specific cloud resource under certain conditions.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM CreateTemporaryAccessKeyByAgency/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM CreateTemporaryAccessKeyByAgency/v3 --skeleton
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
          "domain_id": "d78cbac186b744899480f25bd022f468",
          "domain_name": "IAMDomainA",
          "duration_seconds": 3600,
          "session_user": {
            "name": "SessionUserName"
          }
        },
        "methods": [
          {}
        ],
        "policy": {
          "Statement": [
            {
              "Action": [
                {}
              ],
              "Condition": {
                "{*}": {
                  "{*}": [
                    {}
                  ]
                }
              },
              "Effect": "Allow",
              "Resource": [
                {}
              ]
            }
          ],
          "Version": "1.1"
        }
      }
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM CreateTemporaryAccessKeyByAgency/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  credential.expires_at
    string    Expiration time of the access key and securityToken.
  credential.access
    string    AK.
  credential.secret
    string    SK.
  credential.securitytoken
    string    Obtained access key in ciphertext.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "credential": {
    "access": "E6DX0TF2ZREQ4ZAVM5CS",
    "expires_at": "2020-01-08T02:56:19.587000Z",
    "secret": "w9ePum0qdfac39ErLD0UdjofYkqort6Iw2bmR6Si",
    "securitytoken": "gQpjbi1ub3J0aC0..."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
