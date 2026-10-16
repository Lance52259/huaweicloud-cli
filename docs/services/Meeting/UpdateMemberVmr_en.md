# UpdateMemberVmr

This API is used by an enterprise user to modify information of cloud meeting rooms allocated to the user and personal meeting ID.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/dcs/member/vmr/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Meeting UpdateMemberVmr --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting UpdateMemberVmr --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "allowGustFirst": true,
    "chairPwd": "value",
    "gustFirstNotice": true,
    "gustPwd": "value",
    "vmrName": "value"
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud Meeting UpdateMemberVmr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
