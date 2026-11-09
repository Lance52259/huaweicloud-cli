# UpdateMemberVmr

This API is used by an enterprise user to modify information of cloud meeting rooms allocated to the user and personal meeting ID.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/dcs/member/vmr/{{id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --id
    required    string    path    Unique ID of a cloud meeting room.
  --allowGustFirst
    optional    boolean    body    Whether to allow guests to join the cloud meeting room ahead of the host.
  --chairPwd
    optional    string    body    Host password.
    The value is a string of 4 to 16 numbers.
  --gustFirstNotice
    optional    boolean    body    Whether to notify the cloud meeting room owner after the cloud meeting room is used.
  --gustPwd
    optional    string    body    Guest password. Setting "gustPwd" to empty string indicates that the guest password is not set.
    The value is a string of 4 to 16 numbers.
  --vmrName
    optional    string    body    Cloud meeting room name.
    maxLength：128
    minLength：1
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting UpdateMemberVmr --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting UpdateMemberVmr --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "allowGustFirst": true,
    "chairPwd": "666666",
    "gustFirstNotice": true,
    "gustPwd": "123456",
    "vmrName": "vmrName"
  },
  "path": {
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting UpdateMemberVmr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
