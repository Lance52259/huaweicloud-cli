# ShowCollectorConnection

展示采集连接详情

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/connections/{{connection_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接 ID
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster ShowCollectorConnection/v1 --cli-profile=profileName --project_id=value --connection_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connection_id
    string    UUID
  description
    string    描述信息
  fields.[N].field_id
    string    UUID
  fields.[N].name
    string    所属租户名称
  fields.[N].template_field_id
    string    UUID
  fields.[N].type
    string    value的数据类型
  fields.[N].value
    string    相关值
  module_id
    string    UUID
  name
    string    所属租户名称
  template_id
    string    UUID
  title
    string    相关标题
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connection_id": "c16fb88c-4808-4a2f-86b0-ed03679d53a4",
  "description": "as",
  "fields": [
    {
      "field_id": "84046dd9-988f-4905-b106-a577ea059802",
      "name": "region",
      "template_field_id": "7cb520a6-f79a-411d-811a-060f3c9c1b46",
      "type": "string",
      "value": "asfasfdsafd"
    },
    {
      "field_id": "98242e90-54c7-4c28-b74a-d1e277461862",
      "name": "bucket",
      "template_field_id": "87a05a0e-e2aa-47b4-9b0e-5b2e084b5ee9",
      "type": "string",
      "value": "safdsafdsafd"
    },
    {
      "field_id": "62724440-8c2a-4674-aeed-e6707ebb3613",
      "name": "endpoint",
      "template_field_id": "e614c606-54aa-4c49-a99f-996d1b73a475",
      "type": "string",
      "value": "safafsafdsafsfda"
    }
  ],
  "module_id": "dce585f0-c798-4ef2-a4e6-8c837667c8dc",
  "name": "s3",
  "template_id": "f803edfa-b3b7-4755-843c-91244c8a821b",
  "title": "asfda"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
