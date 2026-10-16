# DeleteReal3DTask

该接口用于删除状态为初始化（INIT）、启动失败（START_FAILED）、运行失败（FAILED）、已停止（STOP_SUCCESS）或运行成功（SUCCESS）的任务。注意：删除任务不影响已完成建模的三维成果影像数据。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`DELETE /v1/real3d/{{workspace_id}}/tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    实景三维任务ID。
  --workspace_id
    required    string    path    工作共享空间ID。
  --
    optional    object    body    -
```

## 请求示例

1. 执行 `hcloud KooMap DeleteReal3DTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap DeleteReal3DTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "": "value"
  },
  "path": {
    "task_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud KooMap DeleteReal3DTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
true
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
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

该云服务暂无内置错误码数据。
