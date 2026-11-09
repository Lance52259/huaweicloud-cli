# KeystoneUpdateUserByAdmin

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to modify IAM user information.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `PATCH /v3/users/{{user_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --user_id
    required    string    path    IAM user ID. For details about how to obtain a user ID, see [Obtaining a User ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --user.description
    optional    string    body    Description of the IAM user.
  --user.domain_id
    optional    string    body    ID of the account to which the IAM user belongs.
  --user.enabled
    optional    boolean    body    Enabling status of the IAM user. true (default value) indicates that the user is enabled. false indicates that the user is disabled.
  --user.name
    optional    string    body    New IAM user name with 5 to 32 characters. The username can contain special characters, but only hyphens (-), underscores (_), and spaces are allowed. It cannot start with a digit.
  --user.password
    optional    string    body    Password of the user.
     - Can contain 6 to 32 characters. The default minimum password length is 6 characters.
     - Must contain at least two of the following character types: uppercase letters, lowercase letters, digits, and special characters.
     - Cannot contain the user's mobile number or email address.
     - Must meet the requirements of the password policy configured on the account settings page.
     - Must be different from the old password.
  --user.pwd_status
    optional    boolean    body    Password status. true means that the password needs to be changed, and false means that the password does not need to be changed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM KeystoneUpdateUserByAdmin/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM KeystoneUpdateUserByAdmin/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "user": {
      "description": "IAMDescription",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "name": "IAMUser",
      "password": "IAMNewPassword@",
      "pwd_status": true
    }
  },
  "path": {
    "user_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM KeystoneUpdateUserByAdmin/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  user.pwd_status
    boolean    Password status. true means that the password needs to be changed, and false means that the password does not need to be changed.
  user.domain_id
    string    ID of the account to which the IAM user belongs.
  user.last_project_id
    string    ID of the project that the IAM user lastly accessed before exiting the system.
  user.name
    string    IAM user name.
  user.description
    string    Description of the IAM user.
  user.password_expires_at
    string    UTC time when the password will expire. null indicates that the password has unlimited validity.
  user.links.self
    string    Resource link.
  user.id
    string    IAM user ID.
  user.enabled
    boolean    Enabling status of the IAM user. true (default value) indicates that the user is enabled. false indicates that the user is disabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "user": {
    "description": "IAMDescription",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "enabled": true,
    "extra": {
      "description": "IAMDescription",
      "last_project_id": "065a7c66da0010992ff7c0031e5a5e7d",
      "pwd_status": false
    },
    "id": "07609fb9358010e21f7bc003751c7c32",
    "last_project_id": "065a7c66da0010992ff7c0031e5a5e7d",
    "links": {
      "self": "https://iam.myhuaweicloud.com/v3/users/07609fb9358010e21f7bc003751c7c32"
    },
    "name": "IAMUser",
    "password_expires_at": null,
    "pwd_status": false
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
