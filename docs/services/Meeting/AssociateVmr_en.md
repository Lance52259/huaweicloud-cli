# AssociateVmr

This API is used by an enterprise administrator to allocate a cloud meeting room to a user or hard terminal. Currently, only TE10, TE20, HUAWEI Board, HUAWEI Bar 500, and HUAWEI Box series hard terminals are supported. The hard terminal that the cloud meeting room is allocated to must be restarted or reactivated. To use the cloud meeting room (such as managing it and scheduling or recording meetings in it), you must allocate the cloud meeting room to a meeting user and use the cloud meeting room as the meeting user.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/usg/dcs/corp/vmr/assign-to-member/{{account}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --account
    required    string    path    User account.
    * If the account and password authentication mode is used, the value is a Huawei Cloud Meeting account.
    * If the app ID authentication mode is used, the value is a third-party user ID.
    > Up to 32 cloud meeting rooms can be allocated to an account.
  --accountType
    optional    integer    query    Account type.
    * 0: Huawei Cloud Meeting account, which is used for account and password authentication.
    * 1: third-party user ID, which is used for app ID authentication.
    Default value: 0.
  --[N]
    optional    array<string>    body    -
```

## Examples

1. Run `hcloud Meeting AssociateVmr --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting AssociateVmr --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "account": "value"
  },
  "query": {
    "accountType": 1
  }
}
```

```bash
hcloud Meeting AssociateVmr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
