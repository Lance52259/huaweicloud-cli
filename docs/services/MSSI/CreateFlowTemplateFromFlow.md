# CreateFlowTemplateFromFlow

根据流创建Flow模板

- 云服务：MSSI（MSSI）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/flows/{{flow_id}}/templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --flow_id
    required    string    path    ID of flow
  --template_label
    required    string    body    模板标签
  --template_name
    required    string    body    模板名称
  --template_description
    optional    string    body    模板描述
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MSSI CreateFlowTemplateFromFlow --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MSSI CreateFlowTemplateFromFlow --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "template_description": "value",
    "template_label": "value",
    "template_name": "value"
  },
  "path": {
    "flow_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MSSI CreateFlowTemplateFromFlow --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apig_url
    string    api流注册到apig的url
  flow_id
    string    ID
  steps.[N]
    array<object>    函数连接器对应functionId
  webhook
    string    webhook触发url的ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apig_url": "URL",
  "flow_id": "297e5dcc7c885182017c885186e20000",
  "steps": "URL",
  "webhook": "URL"
}
```
### 成功响应示例（HTTP 201）

```json
{
  "apig_url": "URL",
  "flow_id": "297e5dcc7c885182017c885186e20000",
  "steps": "URL",
  "webhook": "URL"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "500",
  "error_msg": "failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
