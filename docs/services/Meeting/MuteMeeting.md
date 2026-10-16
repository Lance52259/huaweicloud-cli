# MuteMeeting

该接口用于设置整个会议所有与会者（主持人除外）的静音/取消静音状态。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/mmc/control/conferences/mute`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Conference-Authorization
    required    string    header    会控Token，通过[[获取会控token](https://support.huaweicloud.com/api-meeting/meeting_21_0027.html)](tag:hws)[[获取会控token](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0027.html)](tag:hk)接口获得。
  --conferenceID
    required    string    query    会议ID。
  --isMute
    required    integer    body    - 0: 取消静音
    - 1: 静音
  --allowUnmuteByOneself
    optional    integer    body    是否允许自己解除静音（仅静音时有效），默认为允许。
    - 0: 不允许
    - 1: 允许
```

## 请求示例

1. 执行 `hcloud Meeting MuteMeeting --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting MuteMeeting --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "allowUnmuteByOneself": 1,
    "isMute": 1
  },
  "query": {
    "conferenceID": "value"
  }
}
```

```bash
hcloud Meeting MuteMeeting --cli-profile=profileName --cli-jsonInput=request.json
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
