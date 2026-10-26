# BatchUpdateDevicesStatus

This API is used by an enterprise administrator to modify the terminal status in batches. If hard terminal resources expire and the number of hard terminals in the enterprise exceeds the upper limit, Huawei Cloud Meeting Management Platform automatically disables the hard terminal at random. In this case, the enterprise administrator can use this API to modify the status of hard terminals.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `PUT /v1/usg/dcs/corp/device/status/{{value}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting BatchUpdateDevicesStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting BatchUpdateDevicesStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "value": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting BatchUpdateDevicesStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
