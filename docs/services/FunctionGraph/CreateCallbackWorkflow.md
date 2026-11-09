# CreateCallbackWorkflow

回调工作流

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fgs/workflows/{{workflow_id}}/callback`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workflow-Run-Id
    required    string    header    workflow run id
  --X-Workflow-State-Id
    required    string    header    workflow state id
  --workflow_id
    required    string    path    函数工作流ID
  --output
    required    object    body    工作流的执行结果，JSON格式，仅在status为success时有值
  --result
    required    string    body    执行结果
  --error
    optional    string    body    错误信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud FunctionGraph CreateCallbackWorkflow --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph CreateCallbackWorkflow --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "error": "aaaa",
    "output": {
      "message": "success",
      "result": 200
    },
    "result": "success"
  },
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud FunctionGraph CreateCallbackWorkflow --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  execution_id
    string    错误码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "execution_id": "48aff955-ea10-4ffd-b426-190bc192dc13"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
