# ShowRoomSetting

该接口用于查询指定网络研讨会的高级设置。管理员可查询企业内的网络研讨会高级设置，非管理员只可查询自己预定的网络研讨会的高级设置。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/wss/webinar/open/room-setting/{{conference_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --conference_id
    required    string    path    网络研讨会ID
```

## 请求示例

```bash
hcloud Meeting ShowRoomSetting --cli-profile=profileName --X-Access-Token=value --conference_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  roomIntroduce
    string    网络研讨会介绍。
  cropLogoId
    string    企业Logo的文件id。
  coverPictureId
    string    欢迎界面的文件id。
  showAudienceMode
    string    显示观众人数的模式。默认值为real_time。
    - none: 不显示
    - real_time: 实时显示
  isRedoubleOpen
    string    智能倍增开关。默认值为Y。
    - Y 开启智能倍增
    - N 关闭智能倍增
  baseAudienceCount
    integer    基础设置人数(网络研讨会没人时显示的人数)。默认值为0。取值范围为[0, 10000]。
  multiple
    number    设置倍数(基础人数+真实人数*倍数)。默认值为1.0。 取值范围为[0, 10]，取1位小数。
```

## 输出示例

### 成功响应示例（HTTP 200）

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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "WSS.301000014",
  "error_msg": "PARAMETER.INVALID"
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
