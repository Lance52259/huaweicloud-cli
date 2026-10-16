# UploadAgentFile

上传文件，以供agent或者工作流使用

- 云服务：Versatile（Versatile）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/agent-runtime/upload-file`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    query    **参数解释**：
    空间ID，当前资源所属工作空间
    
    **取值范围**：
    由英文，数字，“-”，“_”组成，不超过64位字符
  --expires
    optional    integer    query    访问授权过期时间（天）
  --is_image
    optional    boolean    query    是否是图片上传
  --file
    required    file    formData    待上传的文件
```

## 请求示例

1. 执行 `hcloud Versatile UploadAgentFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Versatile UploadAgentFile --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "expires": 1,
    "is_image": true,
    "workspace_id": "value"
  }
}
```

```bash
hcloud Versatile UploadAgentFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  url
    string    临时url
  headers.{*}
    string    headers
  file_name
    string    文件名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "file_name": "string",
  "headers": {
    "{*}": "string"
  },
  "url": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string",
  "error_reason": "string",
  "error_suggestion": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string",
  "error_reason": "string",
  "error_suggestion": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string",
  "error_reason": "string",
  "error_suggestion": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string",
  "error_reason": "string",
  "error_suggestion": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
