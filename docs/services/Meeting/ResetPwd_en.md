# ResetPwd

This API is used to reset a user password. After receiving a request, the server resets the user password and returns the result.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/acs/password/reset`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --newPwd
    required    string    body    New login password.
    Password requirements:
    * Password length: 8–32 characters.
    * The password must contain at least two of the following: lowercase letters, uppercase letters, numbers, and special characters `~!@#$%^&*()-_=+\|[{}];:",'<.>/?.
    * The password cannot contain three or more of the same characters consecutively.The password cannot be the same as the name or the reverse of the name (case insensitive).
  --user
    required    string    body    User identity information (mobile number, email address, or user account).
    maxLength：255
    minLength：1
  --passWordType
    optional    integer    body    * 1: temporary password. After the user password is reset, the user may be forced to change the password after logging in to Huawei Cloud Meeting Management Platform based on configurations.
    * Other values: formal password. After the user password is reset, the user does not need to change the password after logging in to Huawei Cloud Meeting Management Platform.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting ResetPwd --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting ResetPwd --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "newPwd": "Huawei123",
    "passWordType": 1,
    "user": "6pn5sq2cd02l828pk01wwy1i"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting ResetPwd --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
