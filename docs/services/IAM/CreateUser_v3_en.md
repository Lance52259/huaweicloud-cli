# CreateUser

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to create an IAM user.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `POST /v3.0/OS-USER/users`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --user.domain_id
    required    string    body    Account ID. For details about how to obtain the account ID, see [Obtaining Account, IAM User, Group, IAM user, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --user.name
    required    string    body    IAM user name. The length limit is 5 to 32 characters. The value can contain special characters, but only hyphens (-), underscores (_), and spaces are allowed. It cannot start with a digit.
  --user.access_mode
    optional    string    body    Access type of the IAM user.
     - default: programmatic access and management console access. This option is the default access type.
     - programmatic: programmatic access.
     - console: management console access.
  --user.areacode
    optional    string    body    Country code. The country code must be used together with a mobile number. The country code of the Chinese mainland is 0086.
  --user.description
    optional    string    body    Description of the IAM user.
  --user.email
    optional    string    body    Email address, which can contain a maximum of 255 characters.
  --user.enabled
    optional    boolean    body    Enabling status of the IAM user. true (default value) indicates that the user is enabled. false indicates that the user is disabled.
  --user.password
    optional    string    body    Password of the user.
     - Can contain 6 to 32 characters. The default minimum password length is 6 characters.
     - Must contain at least two of the following character types: uppercase letters, lowercase letters, digits, and special characters.
     - Cannot contain the user's mobile number or email address.
     - Must meet the requirements of the password policy configured on the account settings page.
  --user.phone
    optional    string    body    Mobile number with a maximum of 32 digits. The mobile number must be used together with a country code.
  --user.pwd_status
    optional    boolean    body    Indicates whether password reset is required at the first login. This setting takes effect when the password parameter is not empty. By default, password reset is required.
  --user.xuser_id
    optional    string    body    ID of the IAM user in the external system. It can contain a maximum of 128 characters, and must be used together with xuser_type.
     > An external system refers to an enterprise management system connected to HUAWEI CLOUD. Parameters xaccount_type, xaccount_id, xdomain_type, xdomain_id, xuser_type, and xuser_id cannot be obtained from HUAWEI CLOUD. Please contact your enterprise administrator.
  --user.xuser_type
    optional    string    body    Type of the IAM user in the external system. The value can contain a maximum of 64 characters. If xuser_type exists and is not equal to TenantIdp, it must be used together with xuser_id and will be verified based on xaccount_type and xdomain_type of the same account.
    
     > An external system refers to an enterprise management system connected to HUAWEI CLOUD. Parameters xaccount_type, xaccount_id, xdomain_type, xdomain_id, xuser_type, and xuser_id cannot be obtained from HUAWEI CLOUD. Please contact your enterprise administrator.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM CreateUser/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM CreateUser/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "user": {
      "access_mode": "default",
      "areacode": "0086",
      "description": "IAMDescription",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "email": "IAMEmail@huawei.com",
      "enabled": true,
      "name": "IAMUser",
      "password": "IAMPassword@",
      "phone": "12345678910",
      "pwd_status": false,
      "xuser_id": "57e9bd87d4394fa380056250a7eb231b",
      "xuser_type": "AGC"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM CreateUser/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  user.access_mode
    string    Access type of the IAM user.
     - default: programmatic access and management console access. This option is the default access type.
     - programmatic: programmatic access.
     - console: management console access.
  user.status
    integer    Status of the IAM user.
  user.pwd_status
    boolean    Indicates whether password reset is required at the first login.
  user.xuser_id
    string    ID of the IAM user in the external system.
     > An external system refers to an enterprise management system connected to HUAWEI CLOUD. Parameters xaccount_type, xaccount_id, xdomain_type, xdomain_id, xuser_type, and xuser_id cannot be obtained from HUAWEI CLOUD. Please contact your enterprise administrator.
  user.xuser_type
    string    Type of the IAM user in the external system.
     > An external system refers to an enterprise management system connected to HUAWEI CLOUD. Parameters xaccount_type, xaccount_id, xdomain_type, xdomain_id, xuser_type, and xuser_id cannot be obtained from HUAWEI CLOUD. Please contact your enterprise administrator.
  user.description
    string    Description of the IAM user.
  user.name
    string    IAM user name with 5 to 32 characters. The username can contain special characters, but only hyphens (-), underscores (_), and spaces are allowed. It cannot start with a digit.
  user.phone
    string    Mobile number with a maximum of 32 digits. The mobile number must be used together with a country code.
  user.is_domain_owner
    boolean    Indicates whether the IAM user is an account administrator.
  user.domain_id
    string    ID of the account to which the IAM user belongs.
  user.enabled
    boolean    Enabling status of the IAM user. true (default value) indicates that the user is enabled. false indicates that the user is disabled.
  user.areacode
    string    Country code. The country code of the Chinese mainland is 0086.
  user.email
    string    Email address.
  user.create_time
    string    Time when the IAM user was created.
  user.xdomain_id
    string    Customer code of the business entity.
  user.xdomain_type
    string    Business entity.
  user.id
    string    IAM user ID.
  user.password_expires_at
    string    UTC time when the password will expire. null indicates that the password has unlimited validity.
  user.default_project_id
    string    Default project id of IAM User.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "user": {
    "areacode": "0086",
    "create_time": "2020-01-06T08:05:16.000000",
    "description": "IAMDescription",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "email": "IAMEmail@huawei.com",
    "enabled": true,
    "id": "07664aec578026691f00c003a950b2e3",
    "is_domain_owner": false,
    "name": "IAMUser",
    "password_expires_at": null,
    "phone": "12345678910",
    "pwd_status": false,
    "status": null,
    "xdomain_id": "",
    "xdomain_type": "",
    "xuser_id": "",
    "xuser_type": ""
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
