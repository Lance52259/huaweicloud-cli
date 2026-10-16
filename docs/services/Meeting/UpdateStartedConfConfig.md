# UpdateStartedConfConfig

该接口用于修改会议配置，包括会议共享是否锁定，允许呼入范围。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/mmc/control/conferences/updateStartedConfConfig`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Conference-Authorization
    required    string    header    会控Token，通过[[获取会控token](https://support.huaweicloud.com/api-meeting/meeting_21_0027.html)](tag:hws)[[获取会控token](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0027.html)](tag:hk)接口获得。
  --conferenceID
    required    string    query    会议ID。
  --allowOpenCamera
    optional    integer    body    与会人自行开启摄像头 0:禁止 1:允许
  --allowRename
    optional    integer    body    是否允许与会人改名 0:不允许 1:允许
  --allowUnmuteByOneself
    optional    integer    body    是否允许自己解除静音，默认为允许
    - 0: 不允许
    - 1: 允许
  --audienceCallInRestriction
    optional    integer    body    网络研讨会观众允许呼入的范围 0：所有用户  2：企业内用户和被邀请用户
  --callInRestriction
    optional    integer    body    允许加入会议的范围。
    - 0: 所有用户
    - 2: 企业内用户
    - 3: 被邀请用户
  --chatPermission
    optional    integer    body    会议聊天权限 1.全员禁止 2.仅允许私聊 3.仅允许公开聊天 4.允许自由聊天
  --clientRecMode
    optional    integer    body    客户端本地录制权限的范围，默认为仅主持人支持本地录制
    - 0: 所有用户
    - 1：全部人可录制
    - 2：部分人可录制
  --freeShare
    optional    integer    body    抢共享权限设置 0:仅主持人/联席 1:所有人可抢共享
  --isLock
    optional    integer    body    锁定会议 0：解锁 1：锁定
  --lockSharing
    optional    integer    body    锁定共享标志位。
    * 0: 不锁定
    * 1: 锁定
```

## 请求示例

1. 执行 `hcloud Meeting UpdateStartedConfConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UpdateStartedConfConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "allowOpenCamera": 1,
    "allowRename": 1,
    "allowUnmuteByOneself": 1,
    "audienceCallInRestriction": 1,
    "callInRestriction": 1,
    "chatPermission": 1,
    "clientRecMode": 1,
    "freeShare": 1,
    "isLock": 1,
    "lockSharing": 1
  },
  "query": {
    "conferenceID": "value"
  }
}
```

```bash
hcloud Meeting UpdateStartedConfConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMC.111072065",
  "error_msg": "CONF_NOT_FOUND_OR_AUTH_FAILED"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
