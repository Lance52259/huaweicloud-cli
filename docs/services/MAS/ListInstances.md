# ListInstances

列举MAS实例

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    企业项目ID
  --name
    optional    string    query    实例名称
  --namespace_id
    optional    string    query    命名空间ID
```

## 请求示例

```bash
hcloud MAS ListInstances --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    -
  data.[N].created_date
    integer    -
  data.[N].description
    string    -
  data.[N].effect
    integer    -
  data.[N].enterprise_project_id
    string    -
  data.[N].enterprise_project_name
    string    -
  data.[N].flavor
    string    -
  data.[N].id
    string    -
  data.[N].name
    string    -
  data.[N].namespace_id
    string    -
  data.[N].namespace_name
    string    -
  data.[N].progress
    string    -
  data.[N].progress_detail.flow_error_message
    string    -
  data.[N].project_id
    string    -
  data.[N].scene
    string    -
  data.[N].site_id
    string    -
  data.[N].status
    string    -
  data.[N].tenant_id
    string    -
  data.[N].type
    string    -
  data.[N].updated_date
    integer    -
  data.[N].user_id
    string    -
  data.[N].user_name
    string    -
  data.[N].version
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "data": [
    {
      "created_date": 0,
      "description": "string",
      "effect": 0,
      "enterprise_project_id": "string",
      "enterprise_project_name": "string",
      "flavor": "TINY",
      "id": "string",
      "name": "string",
      "namespace_id": "string",
      "namespace_name": "string",
      "progress": "string",
      "progress_detail": {
        "flow_error_message": "string"
      },
      "project_id": "string",
      "scene": "string",
      "site_id": "string",
      "status": "INIT",
      "tenant_id": "string",
      "type": "MULTI_AZ",
      "updated_date": 0,
      "user_id": "string",
      "user_name": "string",
      "version": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
