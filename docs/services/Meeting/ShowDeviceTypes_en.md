# ShowDeviceTypes

This API is used by an enterprise administrator to obtain all terminal models.

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/usg/dcs/termdevtype`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
```

## Examples

```bash
hcloud Meeting ShowDeviceTypes --cli-profile=profileName --X-Access-Token=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].type
    string    Terminal type, which is used to distinguish Huawei-developed or third-party terminals.
    * TE: Huawei terminals
    * 3rd: Third-party terminals
  [N].model
    string    Device model. The value is an enumerated type. Currently, only TE series hard terminals are supported. You can obtain the terminal models using the API in [[Obtaining All Terminal Models](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0109.html#ZH-CN_TOPIC_0212714591__table19371178135314)].
    * TE10
    * TE20
    * TE30
    * TE40
    * TE50
    * TE60
    * HUAWEI Box 300
    * HUAWEI Box 500
    * HUAWEI Box 600
    * HUAWEI Box 700
    * HUAWEI Box 900
    * DP300
    * HUAWEI Box 200
    * HUAWEI Box 300
    * HUAWEI Box 500
    * HUAWEI Board
    * polycomcisco
  [N].enableActiveCode
    boolean    Whether activation codes are supported.
  [N].resolution
    string    Screen resolution, which can be 1080p and 720p.
  [N].supportProjectionCode
    boolean    Whether projection codes are supported.
  [N].supportSVC
    boolean    Whether SVC is supported.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "enableActiveCode": true,
    "model": "TE10",
    "resolution": "720P",
    "supportProjectionCode": false,
    "supportSVC": true,
    "type": "TE"
  },
  {
    "enableActiveCode": true,
    "model": "kEJjXW0yx59jNZzz0iodb9OcL1mgrvU0",
    "resolution": "1080P",
    "supportProjectionCode": false,
    "supportSVC": true,
    "type": "3rd"
  }
]
```
### Error response example (HTTP 400)

```json
{
  "error_code": "USG.000000002",
  "error_msg": "Server internal error ",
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
