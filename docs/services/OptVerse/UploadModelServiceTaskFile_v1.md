# UploadModelServiceTaskFile

上传任务依赖的输入文件。

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/model-service/services/{{service_id}}/files/upload`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_id
    required    string    path    **参数解释**：
    模型服务ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
  --file
    required    file    formData    **参数解释**：
    上传的文件。
    **约束限制**：
    仅支持后缀xlsx、xls，同时文件大小需要小于128MB。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud OptVerse UploadModelServiceTaskFile/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OptVerse UploadModelServiceTaskFile/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value",
    "service_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OptVerse UploadModelServiceTaskFile/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  path
    string    **参数解释**：
    上传文件路径。
    **约束限制**：
    不涉及
    **取值范围**：
    长度为[0-1024]个字符。
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "path": "optv/05aad4b97000d2af2f56c0189d1198e6/727d135d-e012-459b-bb40-22d780d6ef33/data.xlsx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
