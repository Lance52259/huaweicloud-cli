# ListGroupMergeRequestTemplates

获取代码组合并请求模板列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/groups/{{group_id}}/merge-requests/templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    integer    path    **参数解释：**
    代码组id，代码组首页，Group ID后的数字Id
    **默认取值：**
    不涉及。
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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListGroupMergeRequestTemplates/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListGroupMergeRequestTemplates/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "group_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "template_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListGroupMergeRequestTemplates/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
    "group_id": 2111987241,
    "id": 2278,
    "is_default": true,
    "is_wip": true,
    "merge_request_title": "title",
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
