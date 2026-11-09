# ListProjectMergeRequestTemplates

获取项目合并请求模板列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/merge-requests/templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --template_name
    optional    string    query    **参数解释：**
    搜索的模板名称
    **取值范围：**
    字符串长度不少于1，不超过100000。
```

## 请求示例

```bash
hcloud CodeArtsRepo ListProjectMergeRequestTemplates/v4 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N]
    array<object>    仓库合并请求模板返回体
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "auto_extract_mr_title": 0,
    "created_at": "2025-03-06T19:56:21+08:00",
    "creator": {
      "avatar_url": null,
      "email": "liujian@example.com",
      "id": 9124,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "dev",
      "state": "active",
      "tenant_name": "example_name",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c",
      "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "description": "description",
    "id": 2278,
    "is_default": true,
    "is_wip": true,
    "merge_request_title": "title",
    "project_id": "4f96a4f00f17466bab756a2379236c85",
    "template_name": "name",
    "updated_at": "2025-03-06T19:56:21+08:00"
  }
]
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
