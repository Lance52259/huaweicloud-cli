# ListRtcAbnormalEvent

查询指定APP下通话的异常明细数据。可查询5天内的数据。

- 云服务：CloudRTC（CloudRTC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/rtc/client/abnormalevent`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    query    应用id
  --end_time
    required    string    query    结束时间。UTC时间，格式：yyyy-mm-ddThh:mm:ssZ，如2020-04-23T06:00:00Z。查询起止时间不超过1个小时，每次查询单个用户时，支持跨天查询，最长1天。
  --start_time
    required    string    query    起始时间。UTC时间，格式：yyyy-mm-ddThh:mm:ssZ，如2020-04-23T06:00:00Z。查询起止时间不超过1个小时，每次查询单个用户时，支持跨天查询，最长1天。
  --room_id
    optional    string    query    房间id
```

## 请求示例

1. 执行 `hcloud CloudRTC ListRtcAbnormalEvent/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudRTC ListRtcAbnormalEvent/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "end_time": "value",
    "room_id": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud CloudRTC ListRtcAbnormalEvent/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  room_id
    string    房间ID
  uid
    string    用户ID
  exp_id
    string    体验ID
  abnormal_list.[N].ts
    string    异常事件的时间戳
  abnormal_list.[N].event_id
    string    异常事件ID
  abnormal_list.[N].peer_id
    string    对端的用户ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "abnormal_list": [
        {
          "event_id": "18",
          "peer_id": "w138",
          "ts": "2020-04-23T08:00:00Z"
        }
      ],
      "exp_id": "954350051",
      "room_id": "ddmax1000-2",
      "uid": "sfu-PLAYER-18708-2-1"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "400",
  "error_msg": "Invalid request parameter: play_domains"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
