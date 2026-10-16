# BatchUpdateDevicesStatus

This API is used by an enterprise administrator to modify the terminal status in batches. If hard terminal resources expire and the number of hard terminals in the enterprise exceeds the upper limit, Huawei Cloud Meeting Management Platform automatically disables the hard terminal at random. In this case, the enterprise administrator can use this API to modify the status of hard terminals.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/dcs/corp/device/status/{{value}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --value
    required    integer    path    Terminal status.
    * 0: enabled.
    * 1: disabled.
  --[N]
    optional    array<string>    body    -
```

## Examples

1. Run `hcloud Meeting BatchUpdateDevicesStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting BatchUpdateDevicesStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "value": 1
  }
}
```

```bash
hcloud Meeting BatchUpdateDevicesStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "USG.201050006",
  "error_msg": "The hard terminal cannot be activated because the purchased hard terminal resources are insufficient.",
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
