# UpdateRoomSetting

保存直播间高级设置。如有部分配置信息修改，则其他未修改的原始值也需要传入，否则部分字段会替换为默认值(即：只支持全量保存)

- Service: Meeting (Meeting)
- API Version: v1
- Request: `POST /v1/wss/webinar/open/room-setting/{{conference_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Access-Token
    required    string    header    Token authentication. Use the value of accessToken in the response to the request for [[Authenticating an App ID](https://support.huaweicloud.com/intl/en-us/api-meeting/meeting_21_0311.html)].
  --conference_id
    required    string    path    Meeting ID.
  --baseAudienceCount
    optional    integer    body    基础设置人数(直播间没人时显示的人数). 取值范围为[0, 10000]。默认值为0
  --coverPictureId
    optional    string    body    封面内容(文件id)，不超过32字符
  --cropLogoId
    optional    string    body    企业Logo（文件id）,不超过32字符
  --isRedoubleOpen
    optional    string    body    智能倍增开关。默认值为Y
    - Y 开启智能倍增
    - N 关闭智能倍增
  --multiple
    optional    number    body    设置倍数(基础人数+真实人数*倍数). 取值范围为[0, 10]，取1位小数。默认值为1.0
  --roomIntroduce
    optional    string    body    直播介绍, 最大不超过500个字符
  --showAudienceMode
    optional    string    body    显示观众人数的模式。默认值为real_time
    - none:不显示
    - real_time:实时显示
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Meeting UpdateRoomSetting --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Meeting UpdateRoomSetting --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "baseAudienceCount": 100,
    "coverPictureId": "1213e0bd3abb11eb937179241b151879",
    "cropLogoId": "16868728f90245ac9a267116a1f28ed0",
    "isRedoubleOpen": "N",
    "multiple": 1.5,
    "roomIntroduce": "带你一起，探索未知世界",
    "showAudienceMode": "none"
  },
  "path": {
    "conference_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Meeting UpdateRoomSetting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "WSS.301000014",
  "error_msg": "PARAMETER.INVALID"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "WSS.301000095",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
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
