# CreateLoginToken

This API is used to obtain a loginToken for logging in through a custom identity broker. LoginTokens are issued to users to log in through custom identity brokers. Each loginToken contains identity and session information of a user. To log in to a cloud service console using a custom identity broker URL, call this API to obtain a loginToken for authentication.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).


 > - A loginToken is valid for 10 minutes.

- Service: IAM (IAM)
- API Version: v3
- Request: `POST /v3.0/OS-AUTH/securitytoken/logintokens`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --auth.securitytoken.access
    required    string    body    AK.
  --auth.securitytoken.id
    required    string    body    SecurityToken of a temporary identity.
    
     A loginToken can be obtained using the securityToken of a custom identity broker user or common user. For details, see [Obtaining a Temporary Access Key and SecurityToken Through a Token](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=IAM&api=CreateTemporaryAccessKeyByToken).
    
    
     A securityToken can be obtained using an agency, and the session_user.name parameter must be specified in the request body. For details, see [Obtaining a Temporary Access Key and SecurityToken Through an Agency](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=IAM&api=CreateTemporaryAccessKeyByAgency).
  --auth.securitytoken.secret
    required    string    body    SK.
  --auth.securitytoken.duration_seconds
    optional    integer    body    Validity period (seconds) of the loginToken. The value ranges from 10 minutes to 12 hours and cannot exceed the expiration time of the temporary securityToken. The default value is 10 minutes.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM CreateLoginToken/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM CreateLoginToken/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auth": {
      "securitytoken": {
        "access": "LUJHNN4WB569PGAPBDFT",
        "duration_seconds": 600,
        "id": "gQpjbi1ub3J0a..",
        "secret": "7qtrm2cku0XubixiVkBOcvMfpnu7H2mLNCUsuFR8"
      }
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM CreateLoginToken/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  logintoken.domain_id
    string    Account ID.
  logintoken.expires_at
    string    Validity period of the loginToken. The default value is 10 minutes.
  logintoken.method
    string    Authentication method. The value is federation_proxy for a custom identity broker user or token for a HUAWEI CLOUD common user.
  logintoken.user_id
    string    User ID.
  logintoken.user_name
    string    Username.
  logintoken.session_id
    string    Session ID.
  logintoken.session_user_id
    string    ID of a custom identity broker user.
  logintoken.session_name
    string    Name of a custom broker user.
     > - This parameter will be returned when you [obtain a temporary access key and securityToken using an agency](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=IAM&api=CreateTemporaryAccessKeyByAgency) and specify the session_user.name parameter in the request body. The value of this parameter is the value of session_user.name.
  logintoken.assumed_by.user.domain.name
    string    Name of the account to which the delegated party belongs.
  logintoken.assumed_by.user.domain.id
    string    Account ID.
  logintoken.assumed_by.user.name
    string    Username of the delegated party.
  logintoken.assumed_by.user.password_expires_at
    string    Expiration time of the password.
  logintoken.assumed_by.user.id
    string    User ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "logintoken": {
    "domain_id": "05262121fb00d5c30fbec013bc17a4a0",
    "expires_at": "2020-01-20T08:18:36.447000Z",
    "method": "token",
    "session_id": "40b328b6683a41b9bf8e7185e9523425",
    "user_id": "0526213b8a80d38a1f31c013edef9a3e",
    "user_name": "IAMUser"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
