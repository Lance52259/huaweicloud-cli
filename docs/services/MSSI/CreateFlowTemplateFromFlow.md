# CreateFlowTemplateFromFlow

根据流创建Flow模板

- 云服务：MSSI（MSSI）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/flows/{{flow_id}}/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud MSSI CreateFlowTemplateFromFlow --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MSSI CreateFlowTemplateFromFlow --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud MSSI CreateFlowTemplateFromFlow --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
