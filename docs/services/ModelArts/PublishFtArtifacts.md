# PublishFtArtifacts

训练任务运行成功后，将产生的模型信息发布到资产中心。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/training-jobs/{{training_job_id}}/ft-artifacts/publish`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --training_job_id
    required    string    path    训练作业ID。获取方法请参见[查询训练作业列表](ListTrainingJobs.xml)。
  --publish_artifacts.[N].artifact_id
    optional    string    body    断点ID,ckpt发布时使用
  --publish_artifacts.[N].asset_code
    optional    string    body    选择模型。
  --publish_artifacts.[N].asset_name
    optional    string    body    模型产物发布后资产名称，默认{源模型名字}-{训练类型}-{训练时间}
  --publish_artifacts.[N].asset_source_type
    optional    string    body    资产来源
  --publish_artifacts.[N].asset_version
    optional    string    body    版本号。
  --publish_artifacts.[N].description
    optional    string    body    发布资产描述信息，{任务名}的最终产出模型
  --publish_artifacts.[N].is_ckpt
    optional    boolean    body    是否是中间产物，false-是模型产物，true-是中间产物
  --publish_artifacts.[N].publish_asset_type
    optional    string    body    模型发布方式
  --publish_artifacts.[N].version_description
    optional    string    body    版本描述。
  --publish_artifacts.[N].visibility
    optional    string    body    全局可见性，用来控制资产是当前空间可见或者全部空间可见，取值current|all。
  --workspace_id
    optional    string    body    工作空间ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts PublishFtArtifacts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts PublishFtArtifacts --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "publish_artifacts": [
      {
        "artifact_id": "string",
        "asset_code": "asset_code",
        "asset_name": "Pangu-NLP-N2-32K-SFT-20250401220401",
        "asset_source_type": "preset",
        "asset_version": "v1",
        "description": "N1模型微调的最终产出模型",
        "is_ckpt": false,
        "publish_asset_type": "NEW_ASSET",
        "version_description": "版本描述",
        "visibility": "string"
      }
    ],
    "workspace_id": "string"
  },
  "path": {
    "project_id": "value",
    "training_job_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts PublishFtArtifacts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  model_id
    string    模型ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "model_id": "28f61af50fc9452aa0ed5ea25c3cc3d3"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.2755",
  "error_msg": "Job not found.",
  "error_solution": "Check whether the training job in the request is valid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
