# UploadModelServiceTaskFile

上传任务依赖的输入文件。

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/model-service/services/{{service_id}}/files/upload`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud OptVerse UploadModelServiceTaskFile/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OptVerse UploadModelServiceTaskFile/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud OptVerse UploadModelServiceTaskFile/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
