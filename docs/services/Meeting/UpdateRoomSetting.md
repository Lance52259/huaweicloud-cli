# UpdateRoomSetting

该接口用于设置指定网络研讨会的高级设置。管理员可设置企业内的网络研讨会高级设置，非管理员只可设置自己预定的网络研讨会的高级设置。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/wss/webinar/open/room-setting/{{conference_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting UpdateRoomSetting --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UpdateRoomSetting --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting UpdateRoomSetting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
