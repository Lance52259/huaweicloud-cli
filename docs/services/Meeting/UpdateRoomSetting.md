# UpdateRoomSetting

该接口用于设置指定网络研讨会的高级设置。管理员可设置企业内的网络研讨会高级设置，非管理员只可设置自己预定的网络研讨会的高级设置。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/wss/webinar/open/room-setting/{{conference_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --conference_id
    required    string    path    网络研讨会ID。
  --baseAudienceCount
    optional    integer    body    基础设置人数(网络研讨会没人时显示的人数)。默认值为0。取值范围为[0, 10000]。
  --coverPictureId
    optional    string    body    欢迎界面的文件id。
  --cropLogoId
    optional    string    body    企业Logo的文件id。
  --isRedoubleOpen
    optional    string    body    智能倍增开关。默认值为Y。
    - Y 开启智能倍增
    - N 关闭智能倍增
  --multiple
    optional    number    body    设置倍数(基础人数+真实人数*倍数)。默认值为1.0。 取值范围为[0, 10]，取1位小数。
  --roomIntroduce
    optional    string    body    网络研讨会介绍。
  --showAudienceMode
    optional    string    body    显示观众人数的模式。默认值为real_time。
    - none: 不显示
    - real_time: 实时显示
```

## 请求示例

1. 执行 `hcloud Meeting UpdateRoomSetting --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UpdateRoomSetting --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "baseAudienceCount": 1,
    "coverPictureId": "value",
    "cropLogoId": "value",
    "isRedoubleOpen": "value",
    "multiple": 1,
    "roomIntroduce": "value",
    "showAudienceMode": "value"
  },
  "path": {
    "conference_id": "value"
  }
}
```

```bash
hcloud Meeting UpdateRoomSetting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "WSS.301000014",
  "error_msg": "PARAMETER.INVALID"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "WSS.301000095",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "WSS.301000095",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "WSS.301000099",
  "error_msg": "PARAM.SYSTEM.ERROR"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
