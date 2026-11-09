# UpdatePwd

This API is used by an enterprise user to change the password. When the server receives a request, it changes the password and returns the result.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/acs/password`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --account
    required    string    body    Account, which must contain the domain name.
    maxLength: 255
    minLength: 1
  --newPwd
    required    string    body    New login password.
    Password requirements:
    * The password contains 8 to 32 characters.
    * The password must contain at least two of the following: lowercase letters, uppercase letters, numbers, and special characters (`~!@#$%^&*()-_=+\|[{}];:",'<.>/?).
    * The new password must be different from the old password.
    * The password cannot be updated within five minutes after the last password change.
    * The new password cannot be the same as passwords used recently.
    * The password cannot contain three or more of the same characters consecutively.
    * The password cannot be the same as the name or the reverse of the name (case insensitive).The new password and old password must contain at least two different characters.
  --oldPwd
    required    string    body    Old login password.
    maxLength: 255
    minLength: 1
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting UpdatePwd --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting UpdatePwd --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "account": "3h1j64307qup927xd96xx90lv329er7809v0521l5071377nxr951n43q59t1e0s",
    "newPwd": "Huawei123",
    "oldPwd": "Qdjtufjwr4$4"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting UpdatePwd --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
