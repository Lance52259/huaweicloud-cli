# ListUserTagHead

获取用户标签头

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/tags/head`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    required    string    query    用户类型，支持用户类型：user, userGroup
  --limit
    optional    integer    query    返回条目数，默认值10
  --offset
    optional    integer    query    返回条目的起始offset，默认值0
```

## 请求示例

```bash
hcloud DataArtsInsight ListUserTagHead --cli-profile=profileName --project_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数据条数
  page_data.[N].tag_description
    string    tagDescription
  page_data.[N].tag_id
    string    tagId
  page_data.[N].tag_name
    string    tagName
  page_data.[N].tag_type
    string    用户或者用户组
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "page_data": [
    {
      "tag_description": "string",
      "tag_id": "string",
      "tag_name": "string",
      "tag_type": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
