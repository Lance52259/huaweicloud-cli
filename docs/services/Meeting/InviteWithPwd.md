# InviteWithPwd

该接口用于通过会议ID和密码邀请与会者。一般用于App已知会议ID和来宾密码，通过扫码等方式获取其他终端的SIP号码后，使用该接口将其他终端邀请加入会议中。
> 需要管理员在企业的“会议设置”>“来宾扫码邀请任意硬终端入会”设置成打开，才允许通过来宾密码邀请其他终端入会。


- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/mmc/control/conferences/inviteWithPwd`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --conferenceID
    required    string    query    会议ID。
  --callNum
    required    string    body    被邀请者的SIP号码。
  --confID
    required    string    body    会议ID。
  --pwd
    required    string    body    会议的密码（主持人或者来宾）。
  --isNotOverlayPidName
    optional    boolean    body    是否不叠加会场名（VDC场景下适用）。
  --numBelongsType
    optional    integer    body    SIP号码类型。默认是0。
    * 0：华为云会议的号码
    * 1：VC会议的号码
  --orgID
    optional    string    body    被邀请者所属企业ID。
```

## 请求示例

1. 执行 `hcloud Meeting InviteWithPwd --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting InviteWithPwd --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "callNum": "value",
    "confID": "value",
    "isNotOverlayPidName": true,
    "numBelongsType": 1,
    "orgID": "value",
    "pwd": "value"
  },
  "query": {
    "conferenceID": "value"
  }
}
```

```bash
hcloud Meeting InviteWithPwd --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MMC.111072065",
  "error_msg": "CONF_NOT_FOUND_OR_AUTH_FAILED"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
