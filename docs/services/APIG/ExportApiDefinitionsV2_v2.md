# ExportApiDefinitionsV2

导出分组下API的定义信息。导出文件内容符合swagger标准规范，API网关自定义扩展字段请参考《API网关用户指南》的“导入导出API：扩展定义”章节。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/openapi/export`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --oas_version
    optional    string    query    OpenAPI版本
  --env_id
    required    string    body    API分组发布的环境ID
  --group_id
    required    string    body    API分组ID
  --apis.[N]
    optional    array<string>    body    导出的API ID列表
  --define
    optional    string    body    导出API的定义范围：
    - spec：基础定义，只包括api前端定义
    - proxy：全量定义，包括api前后端定义
    - all：扩展定义，包括api前后端定义以及流控、访问控制、自定义认证等扩展定义
    - dev：开发定义，包括未发布的api的前后端定义
  --type
    optional    string    body    导出的API定义的格式。
    - json
    - yaml
    - yml
  --version
    optional    string    body    导出的API定义版本，默认为当前时间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG ExportApiDefinitionsV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ExportApiDefinitionsV2/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apis": [
      {}
    ],
    "define": "spec",
    "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
    "group_id": "aa35dd27fcb9475f8b1b19669ba60309",
    "type": "json",
    "version": "v1"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "oas_version": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG ExportApiDefinitionsV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
        导出的API定义信息文件，文件编码方式为二进制编码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2001",
  "error_msg": "The request parameters must be specified,parameterName:env_id. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3001",
  "error_msg": "API group c77f5e81d9cb4424bf704ef2b0ac7600 does not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
