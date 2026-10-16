# SetParticipantView

该接口用于专业会议终端（如TE系列等）选看其他与会者。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/mmc/control/conferences/partView`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Conference-Authorization
    required    string    header    会控Token，通过[[获取会控token](https://support.huaweicloud.com/api-meeting/meeting_21_0027.html)](tag:hws)[[获取会控token](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0027.html)](tag:hk)接口获得。
  --conferenceID
    required    string    query    会议ID。
  --participantID
    required    string    query    专业会议终端的与会者标识。
  --participantID
    required    string    body    被选看的与会者标识。
  --viewType
    required    integer    body    选看类型。
    - 2: 选看会场
```

## 请求示例

1. 执行 `hcloud Meeting SetParticipantView --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SetParticipantView --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "participantID": "value",
    "viewType": 1
  },
  "query": {
    "conferenceID": "value",
    "participantID": "value"
  }
}
```

```bash
hcloud Meeting SetParticipantView --cli-profile=profileName --cli-jsonInput=request.json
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
