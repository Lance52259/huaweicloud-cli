# ShowRoomSetting

查询直播间高级设置

- Service: Meeting (Meeting)
- API Version: v1
- Request: `GET /v1/wss/webinar/open/room-setting/{{conference_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --conference_id
    required    string    path    Meeting ID.
```

## Examples

```bash
hcloud Meeting ShowRoomSetting --cli-profile=profileName --X-Access-Token=value --conference_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  roomIntroduce
    string    直播介绍, 最大不超过500个字符
  cropLogoId
    string    企业Logo（文件id）,不超过32字符
  coverPictureId
    string    封面内容(文件id)，不超过32字符
  showAudienceMode
    string    显示观众人数的模式。默认值为real_time
    - none:不显示
    - real_time:实时显示
  isRedoubleOpen
    string    智能倍增开关。默认值为Y
    - Y 开启智能倍增
    - N 关闭智能倍增
  baseAudienceCount
    integer    基础设置人数(直播间没人时显示的人数). 取值范围为[0, 10000]。默认值为0
  multiple
    number    设置倍数(基础人数+真实人数*倍数). 取值范围为[0, 10]，取1位小数。默认值为1.0
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "baseAudienceCount": 100,
  "coverPictureId": "aeb9d18d3a9a11eb92bf678411acc943",
  "coverVideoId": "eb1c20b32fe411eba39effdbcda344ac",
  "cropLogoId": "9b5acc8a2fe411eba39eb7b3f094e0f7",
  "isRedoubleOpen": "Y",
  "multiple": 1.5,
  "roomIntroduce": "欢迎来到XXX直播间",
  "showAudienceMode": "real_time"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "WSS.301000014",
  "error_msg": "PARAMETER.INVALID"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "WSS.301000095",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "WSS.301000099",
  "error_msg": "PARAM.SYSTEM.ERROR"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
