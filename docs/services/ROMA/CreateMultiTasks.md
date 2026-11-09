# CreateMultiTasks

创建组合任务

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fdi/instances/{{instance_id}}/multi-tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --operation_types.[N]
    required    array<string>    body    需要支持的操作类型，支持多选，至少需要选择以下一种：
    - INSERT
    - UPDATE
    - DELETE
  --task_name
    required    string    body    任务名称，只能以字母、数字为开头，包含字母、数字和 . _ -  3~100个字符
  --description
    optional    string    body    描述信息
  --source_app_id
    optional    string    body    源端数据源所属集成应用ID
  --target_app_id
    optional    string    body    目标端数据源所属集成应用ID
  --task_id
    optional    string    body    任务ID，可以为空
  --task_tag
    optional    string    body    任务标签,只能包含字母、数字、中划线、下划线
  --task_type
    optional    string    body    任务类型，目前组合任务仅支持实时任务
    - REALTIME (实时)
    - TIMING (定时)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA CreateMultiTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CreateMultiTasks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "crate task",
    "operation_types": [
      {}
    ],
    "source_app_id": "eaaa8ad0-f967-416a-ab73-d995ef656e89",
    "target_app_id": "eaaa8ad0-f967-416a-ab73-d995ef656e89",
    "task_id": "5b481c5c8e564ee4a301577e31d95159",
    "task_name": "fdi_task_v2mysql-tomysql",
    "task_tag": "fdi_autotest",
    "task_type": "REALTIME"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ROMA CreateMultiTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID, 可为空
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "FDI.3150",
  "error_msg": "The task list is empty."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "FDI.3083",
  "error_msg": "One or more scheduled tasks are not configured with scheduled plans."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
