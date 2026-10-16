# CreateConfToken

该接口用于获取正在召开会议的会控Token（未开始的会议调用该接口返回失败）。Token有效期是半个小时。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/mmc/control/conferences/token`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Login-Type
    required    integer    header    请求类型。
    - 1: 业务固定为1。
  --X-Password
    required    string    header    会议的主持人密码。
    > 对于会控Token保活场景，不对主持人密码鉴权。
  --X-Conference-Authorization
    optional    string    header    会控Token。
    > * 仅会控Token保活场景需要携带
    > * 如果会话已过期并且请求中携带了密码，则进行重新鉴权并回复新的会控Token
  --X-Nonce
    optional    string    header    用户临时nonce token。
  --conferenceID
    required    string    query    会议ID。
    > 创建会议时返回的conferenceID。不是vmrConferenceID。
```

## 请求示例

1. 执行 `hcloud Meeting CreateConfToken --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting CreateConfToken --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "conferenceID": "value"
  }
}
```

```bash
hcloud Meeting CreateConfToken --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.token
    string    会控Token。有效期半个小时。
  data.tmpWsToken
    string    会控WebSocket建链鉴权Token。
  data.wsURL
    string    会控WebSocket建链URL。
  data.role
    integer    会议中的角色。
    * 0 ：普通与会者
    * 1 ：会议主持人
  data.expireTime
    integer    会控Token过期时间戳（单位：毫秒）。
  data.userID
    string    会议预定者的用户UUID。
  data.orgID
    string    会议所属企业ID。
  data.participantID
    string    终端请求时，返回终端入会后会场ID。
    > 该参数将废弃，请勿使用。
  data.confTokenExpireTime
    integer    会控Token有效时长（单位秒）。
  data.vmrCurrentConfID
    string    云会议室会议的当前会议ID。
  data.supportNotifyType.[N]
    array<string>    会控WebSocket消息推送支持类型。
  addressToken
    string    企业通讯录查询临时Token。
  gloablPublicIP
    string    华为云会议Portal地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "addressToken": "cnrWgVRDFvdEi3VAUB5qFO5zmiNZiFCmnxQz",
  "data": {
    "confTokenExpireTime": 1800,
    "expireTime": 1582189609629,
    "orgID": "40454",
    "supportNotifyType": [
      "INCREMENT"
    ],
    "tmpWsToken": "1304f1e731510954c82c3af886a69f78ba0a7b8ade84d087",
    "token": "7e4c72a1fb744b8bc15a4b29be0b585151e508225a33c219",
    "userID": "ff80808167ef1edf0167f339533d05a6",
    "vmrCurrentConfID": "914346822",
    "wsURL": "wss://r1.meeting.huaweicloud.com"
  },
  "gloablPublicIP": "meeting.huaweicloud.com"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMC.111072065",
  "error_msg": "CONF_NOT_FOUND_OR_AUTH_FAILED"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
