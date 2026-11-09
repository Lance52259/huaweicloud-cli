# UpdateComponentAction

通过组件ID下发组件任务。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/cas/applications/{{application_id}}/components/{{component_id}}/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    应用id
  --component_id
    required    string    path    组件id
  --action
    required    string    body    -
  --parameters.hosts.[N]
    optional    array<string>    body    use for vmapp scale
  --parameters.replica
    optional    integer    body    use for sacle, scale to specified replica
  --parameters.version
    optional    string    body    use for rollback, rollback to specified version
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ServiceStage UpdateComponentAction/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage UpdateComponentAction/v3 --skeleton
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
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ServiceStage UpdateComponentAction/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务id
  result
    string    任务结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "string",
  "result": "succeeded"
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
