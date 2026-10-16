# StopReal3DTask

可停止任务状态为等待中（PENDING）、启动中（STARTING）或者运行中（RUNNING）的任务。

- 等待中（PENDING）的任务执行停止后将更新为初始化（INIT）状态。
- 启动中（STARTING）和正在运行（RUNNING）的任务执行停止后将更新为停止中（STOPPING）状态，并且在停止完成后更新为已停止（STOP_SUCCESS）状态。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`POST /v1/real3d/{{workspace_id}}/tasks/{{task_id}}/stop`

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

1. 执行 `hcloud KooMap StopReal3DTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap StopReal3DTask --skeleton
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
hcloud KooMap StopReal3DTask --cli-profile=profileName --cli-jsonInput=request.json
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
