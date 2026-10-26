# KeystoneListUsers

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to list all IAM users.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/users`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    optional    string    query    Account ID. For details about how to obtain the account ID, see [Obtaining the Account ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --enabled
    optional    boolean    query    Enabling status of the IAM user. true (default value) indicates that the user is enabled. false indicates that the user is disabled.
  --name
    optional    string    query    IAM user name.
  --password_expires_at
    optional    string    query    Password expiration date. Format: password_expires_at={operator}:{timestamp}. Timestamp format: YYYY-MM-DDTHH:mm:ssZ. Example:
    
     ```
    
     password_expires_at=lt:2016-12-08T22:02:00Z
    
     ```
    
     > - The value of operator can be lt, lte, gt, gte, eq, or neq.
    
     > - lt: The expiration time is earlier than timestamp.
    
     > - lte: The expiration time is earlier than or equal to timestamp.
    
     > - gt: The expiration time is later than timestamp.
    
     > - gte: The expiration time is later than or equal to timestamp.
    
     > - eq: The expiration time is equal to timestamp.
    
     > - neq: The expiration time is not equal to timestamp.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM KeystoneListUsers/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM KeystoneListUsers/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_id": "value",
    "enabled": true,
    "name": "value",
    "password_expires_at": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM KeystoneListUsers/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  links.self
    string    Resource link.
  links.previous
    string    Previous resource link.
  links.next
    string    Next resource link.
  users.[N].pwd_status
    boolean    Password status. true means that the password needs to be changed, and false means that the password does not need to be changed.
  users.[N].domain_id
    string    ID of the account to which the IAM user belongs.
  users.[N].last_project_id
    string    ID of the project that the IAM user lastly accessed before exiting the system.
  users.[N].name
    string    IAM user name.
  users.[N].description
    string    Description of the IAM user.
  users.[N].password_expires_at
    string    UTC time when the password will expire. null indicates that the password has unlimited validity.
  users.[N].links.self
    string    Resource link.
  users.[N].links.previous
    string    Previous resource link.
  users.[N].links.next
    string    Next resource link.
  users.[N].id
    string    IAM user ID.
  users.[N].enabled
    boolean    Enabling status of the IAM user. true (default value) indicates that the user is enabled. false indicates that the user is disabled.
  users.[N].pwd_strength
    string    Password strength. The value can be high, mid, or low.
  users.[N].access_mode
    string    Access type of the IAM user.
     - default: programmatic access and management console access. This option is the default access type.
     - programmatic: programmatic access.
     - console: management console access.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.huaweicloud.com/v3/users"
  },
  "users": [
    {
      "description": "IAMDescriptionA",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "07667db96a00265f1fc0c003a3b1c6cd",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/users/07667db96a00265f1fc0c003a3b1c6cd"
      },
      "name": "IAMUserA",
      "password_expires_at": null
    },
    {
      "description": "IAMDescriptionB",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "id": "07609fb9358010e21f7bc003751c7c32",
      "last_project_id": "065a7c66da0010992ff7c0031e5a5e7d",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/users/07609fb9358010e21f7bc003751c7c32"
      },
      "name": "IAMUserB",
      "password_expires_at": null,
      "pwd_status": true
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
