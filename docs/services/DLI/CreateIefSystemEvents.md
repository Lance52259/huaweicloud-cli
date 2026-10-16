# CreateIefSystemEvents

该API用于处理IEF系统事件上报

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/edgesrv/system-events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data.event_type
    required    string    body    资源类型
  --data.name
    required    string    body    资源名称
  --data.operation
    required    string    body    资源的操作类型
  --data.timestamp
    required    integer    body    事件产生的时间戳
  --data.topic
    required    string    body    消息发送的Topic
  --data.attributes
    optional    string    body    资源的属性
```

## 请求示例

1. 执行 `hcloud DLI CreateIefSystemEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateIefSystemEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data": {
      "attributes": "value",
      "event_type": "value",
      "name": "value",
      "operation": "value",
      "timestamp": 1,
      "topic": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI CreateIefSystemEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": "true",
  "message": "IEF 系统事件处理成功"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.28208",
  "error_msg": "IEF系统事件处理失败"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
