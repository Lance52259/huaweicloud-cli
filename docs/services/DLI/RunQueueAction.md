# RunQueueAction

该功能用于重新启动队列、扩容队列、缩容队列。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/queues/{{queue_name}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --queue_name
    required    string    path    -
  --action
    required    string    body    执行动作：restart：重启scale_out：扩容scale_in：缩容，目前只支持restart、scale_out、scale_in。
  --cu_count
    optional    integer    body    队列的实际CU。
  --force
    optional    boolean    body    是否强制重启，action为restart时可选择配置，默认为false。
```

## 请求示例

1. 执行 `hcloud DLI RunQueueAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI RunQueueAction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "cu_count": 1,
    "force": true
  },
  "path": {
    "project_id": "value",
    "queue_name": "value"
  }
}
```

```bash
hcloud DLI RunQueueAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "Restart success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.0008",
  "error_msg": "There is no queue named test"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DLI.0015",
  "error_msg": "Token info for token is null, return."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
