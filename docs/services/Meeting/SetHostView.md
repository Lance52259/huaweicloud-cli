# SetHostView

该接口用于主持人轮询、主持人选看多画面、主持人选看会场操作。只适用于专业会议终端（如TE系列等）为主持人的场景。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/mmc/control/conferences/chairView`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Conference-Authorization
    required    string    header    会控Token，通过[[获取会控token](https://support.huaweicloud.com/api-meeting/meeting_21_0027.html)](tag:hws)[[获取会控token](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0027.html)](tag:hk)接口获得。
  --conferenceID
    required    string    query    会议ID。
  --viewType
    required    integer    body    主持人观看的画面类型。
    - 0: 主持人轮询
    - 1: 主持人观看多画面
    - 2: 主持人选看会场
  --participantID
    optional    string    body    被主持人选看的会场。
    当为主持人选看会场时为必填参数。
  --status
    optional    integer    body    启动/停止轮询。
    主持人轮询时，必填字段。
    - 0: 停止轮询
    - 1: 启动轮询
  --switchTime
    optional    integer    body    轮询间隔，单位：秒。
    主持人轮询时，必填字段。
    范围:[10-120]，默认值：10。
```

## 请求示例

1. 执行 `hcloud Meeting SetHostView --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SetHostView --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "participantID": "value",
    "status": 1,
    "switchTime": 1,
    "viewType": 1
  },
  "query": {
    "conferenceID": "value"
  }
}
```

```bash
hcloud Meeting SetHostView --cli-profile=profileName --cli-jsonInput=request.json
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
