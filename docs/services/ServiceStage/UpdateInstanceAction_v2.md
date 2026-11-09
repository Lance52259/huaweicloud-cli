# UpdateInstanceAction

通过此API获取对组件实例的操作。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cas/applications/{{application_id}}/components/{{component_id}}/instances/{{instance_id}}/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    应用ID。
  --component_id
    required    string    path    组件ID。
  --instance_id
    required    string    path    组件实例ID。
  --action
    required    string    body    操作，支持start, stop, restart, scale, rollback。
  --parameters.hosts.[N]
    optional    array<string>    body    ECS ID列表，指定虚机扩容时部署的ECS主机。
  --parameters.replica
    optional    integer    body    实例数，在scale操作时提供。
  --parameters.version
    optional    string    body    版本号，在rollback操作时提供，通过查询快照接口获取。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ServiceStage UpdateInstanceAction/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage UpdateInstanceAction/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "start",
    "parameters": {
      "hosts": [
        {}
      ],
      "replica": 0,
      "version": "string"
    }
  },
  "path": {
    "application_id": "value",
    "component_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ServiceStage UpdateInstanceAction/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    Job ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
