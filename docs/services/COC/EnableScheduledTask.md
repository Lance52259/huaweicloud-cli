# EnableScheduledTask

根据ID启用定时运维任务。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/schedule/task/{{task_id}}/enable`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    ID of ScheduledTask
  --ticket_infos.[N].scope_id
    optional    string    body    region id
  --ticket_infos.[N].target_id
    optional    string    body    四号单关联的应用id
  --ticket_infos.[N].ticket_id
    optional    string    body    四号单id
  --ticket_infos.[N].ticket_type
    optional    string    body    四号单类型，可选CHANGE/INCIDENT/ALARM/WARROOM
```

## 请求示例

1. 执行 `hcloud COC EnableScheduledTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC EnableScheduledTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ticket_infos": [
      {
        "scope_id": "value",
        "target_id": "value",
        "ticket_id": "value",
        "ticket_type": "value"
      }
    ]
  },
  "path": {
    "task_id": "value"
  }
}
```

```bash
hcloud COC EnableScheduledTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    响应数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
