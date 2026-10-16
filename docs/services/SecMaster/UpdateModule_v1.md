# UpdateModule

更新模块

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/modules/{{module_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --module_id
    required    string    path    模块ID
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --name
    required    string    body    名称
  --boa_version
    optional    string    body    BOA底座版本
  --cloud_pack_id
    optional    string    body    订阅包id
  --cloud_pack_name
    optional    string    body    订阅包名称
  --cloud_pack_version
    optional    string    body    订阅包版本
  --data_query
    optional    string    body    数据查询方式
  --description
    optional    string    body    描述
  --metric_ids
    optional    string    body    section类模块关联的指标id
  --module_json
    optional    string    body    布局模块相关信息
  --module_type
    optional    string    body    模块类型,tab/section
  --thumbnail
    optional    string    body    模块缩略图
  --update_time
    optional    string    body    更新时间
```

## 请求示例

1. 执行 `hcloud SecMaster UpdateModule/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdateModule/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "boa_version": "value",
    "cloud_pack_id": "value",
    "cloud_pack_name": "value",
    "cloud_pack_version": "value",
    "data_query": "value",
    "description": "value",
    "metric_ids": "value",
    "module_json": "value",
    "module_type": "value",
    "name": "value",
    "thumbnail": "value",
    "update_time": "value"
  },
  "path": {
    "module_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdateModule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  request_id
    string    请求ID
  success
    boolean    请求结果
  data.cloud_pack_id
    string    订阅包id
  data.cloud_pack_name
    string    订阅包名称
  data.cloud_pack_version
    string    订阅包版本
  data.create_time
    string    创建时间
  data.creator_id
    string    创建者ID
  data.description
    string    描述信息
  data.en_description
    string    英文描述
  data.id
    string    模块ID
  data.module_json
    string    模块相关信息，当module为指标卡片时，items中的字段id也为指标id
  data.name
    string    名称
  data.en_name
    string    英文名称
  data.project_id
    string    租户ID
  data.workspace_id
    string    工作空间ID
  data.update_time
    string    更新时间
  data.thumbnail
    string    模块缩略图
  data.module_type
    string    模块类型,tab/section
  data.tag
    string    模块标签
  data.is_built_in
    boolean    是否为系统模块
  data.data_query
    string    数据查询方式
  data.boa_version
    string    BOA底座版本
  data.version
    string    安全云脑版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
  "data": {
    "boa_version": "v3",
    "cloud_pack_id": "cloud",
    "cloud_pack_name": "cloud",
    "cloud_pack_version": "v1",
    "description": "This is my tab",
    "en_description": "This is my tab",
    "en_name": "test",
    "id": "a2a6a89e-07cf-413c-a823-94a073239b2d",
    "module_json": "eyJpdGVtcyI6W3siZGF0YWNsYXNzX25hbWUiOiLmjIfmoIciLCJjYXNlX3NlbnNpdGl2ZWQiOmZhbHNlLCJjbG91ZF9wYWNrX2lkIjoiIiwiY2xvdWRfcGFja19uYW1lIjoiIiwiY2xvdWRfcGFja192ZXJzaW9uIjoiIiwiaXNfYnVpbHRfaW4iOmZhbHNlLCJjcmVhdGFibGUiOm51bGwsImNyZWF0ZV90aW1lIjoiMjAyMi0wMy0xNVQxMDozOTowOVorMDgwMCIsImNyZWF0b3JfaWQiOiIiLCJjcmVhdG9yX25hbWUiOiIiLCJkZWZhdWx0X3ZhbHVlIjoiWFhYWFhYWFhYWFhYIiwiZW5fZGVmYXVsdF92YWx1ZSI6IiIsImRlc2NyaXB0aW9uIjoiIiwiZW5fZGVzY3JpcHRpb24iOiIiLCJkaXNwbGF5X3R5cGUiOiJwaWUiLCJlZGl0YWJsZSI6bnVsbCwiZXh0cmFfanNvbiI6InsieC1sYWJlbCI6InRpbWUiLCJ5LWxhYmVsIjoidmFsdWUiLCJhcGkiOiIveHh4eC8ifSIsImZpZWxkX2tleSI6IlhYWFhYWFgiLCJuYW1lIjoiWFhYWFhYIiwiZW5fbmFtZSI6IiIsImZpZWxkX3Rvb2x0aXAiOiIiLCJmaWVsZF90eXBlIjoicGllIiwiaWQiOiIyMWQ3MjliOC0yZmE0LTRlNjEtODJlZi1jN2ZhNGJmZjAyZWYiLCJpdV90eXBlIjpudWxsLCJqc29uX3NjaGVtYSI6IiIsIm1haW50YWluYWJsZSI6bnVsbCwibW9kaWZpZXJfaWQiOiIiLCJtb2RpZmllcl9uYW1lIjoiIiwicmVhZG9ubHkiOmZhbHNlLCJyZXF1aXJlZCI6ZmFsc2UsInNlYXJjaGFibGUiOmZhbHNlLCJ1cGRhdGVfdGltZSI6IjIwMjItMDMtMTVUMTA6Mzk6MDlaKzA4MDAiLCJ1c2VkX2J5Ijoic2VjdXJpdHlyZXBvcnQiLCJ2aXNpYmxlIjp0cnVlfV19",
    "module_type": "tab",
    "name": "MyXXX",
    "project_id": "81fee81ab75a48a7b38e6586868688e7",
    "tag": "test",
    "thumbnail": "xxxxxx",
    "version": "25.2.0",
    "workspace_id": "8ace3994-5fab-429b-ae44-9b4307c5b694"
  },
  "message": "Error message",
  "success": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
