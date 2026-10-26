# RejectManualReview

驳回人工审核

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v5/{{project_id}}/api/pipelines/{{pipeline_id}}/pipeline-runs/{{pipeline_run_id}}/jobs/{{job_run_id}}/steps/{{step_run_id}}/refuse`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_run_id
    required    string    path    流水线任务ID
  --pipeline_id
    required    string    path    流水线ID
  --pipeline_run_id
    required    string    path    流水线运行实例ID
  --step_run_id
    required    string    path    流水线步骤ID
  --approval_description
    optional    string    query    审核意见
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsPipeline RejectManualReview --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline RejectManualReview --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "job_run_id": "value",
    "pipeline_id": "value",
    "pipeline_run_id": "value",
    "project_id": "value",
    "step_run_id": "value"
  },
  "query": {
    "approval_description": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline RejectManualReview --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
