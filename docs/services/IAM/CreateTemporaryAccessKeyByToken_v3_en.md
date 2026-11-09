# CreateTemporaryAccessKeyByToken

This API is used to obtain a temporary access key and securityToken using a token.

 A temporary access key and securityToken are issued by the system to IAM users, and can be valid for 15 minutes to 24 hours. The temporary access key and securityToken follow the principle of least privilege. A temporary access key must be used together with a securityToken, and the x-security-token field must be included in the request header. For more information, see [API Request Signing Guide](https://support.huaweicloud.com/en-us/devg-apisign/api-sign-provide.html).


 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `POST /v3.0/OS-CREDENTIAL/securitytokens`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --auth.identity.methods.[N]
    required    array<string>    body    Authentication method. The value of this field is ["token"].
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
  --auth.identity.token.duration_seconds
    optional    integer    body    Validity period (in seconds) of the AK/SK and securityToken. The value ranges from 15 minutes to 24 hours. The default value is 15 minutes.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM CreateTemporaryAccessKeyByToken/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM CreateTemporaryAccessKeyByToken/v3 --skeleton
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
        },
        "token": {
          "duration_seconds": 3600
        }
      }
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM CreateTemporaryAccessKeyByToken/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    "access": "NZFAT5VNWEJDGZ4PZ8CG",
    "expires_at": "2020-01-08T03:50:07.574000Z",
    "secret": "riEoWsy3qO0BvgwfkoLVgCUvzgpjBBcvdqM0hbk0",
    "securitytoken": "gQpjbi1ub3J0aC00jD4Ej..."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
