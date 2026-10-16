# BatchUpdateUserStatus

This API is used to modify user status in batches as an enterprise administrator. When some user account resources or third-party whiteboard resources expire and the number of user accounts or third-party whiteboard access accounts in the enterprise exceeds the upper limit, Huawei Cloud Meeting Management Platform will automatically disable the accounts at random. In this case, the enterprise administrator can use this API to modify the user status.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/dcs/corp/member/status/{{value}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --value
    required    integer    path    New user status.
    * 0: normal
    * 1: disabled.
  --accountType
    optional    integer    query    Account type.
    * 0: Huawei Cloud Meeting account, which is used for account and password authentication.
    * 1: third-party user ID, which is used for app ID authentication.
    Default value: 0.
  --[N]
    optional    array<string>    body    -
```

## Examples

1. Run `hcloud Meeting BatchUpdateUserStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting BatchUpdateUserStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "value": 1
  },
  "query": {
    "accountType": 1
  }
}
```

```bash
hcloud Meeting BatchUpdateUserStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "USG.201040000",
  "error_msg": "The user does not exist.",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "USG.000000004",
  "error_msg": "Illegal request",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
