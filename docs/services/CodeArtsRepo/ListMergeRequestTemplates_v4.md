# ListMergeRequestTemplates

获取合并请求模板列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --view
    required    string    query    **参数解释：**
    结果集返回的范围
    **取值范围：**
    - default，返回模板名称为“default template”的模板。
    - list，返回模板列表。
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

1. 执行 `hcloud CodeArtsRepo ListMergeRequestTemplates/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListMergeRequestTemplates/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "template_name": "value",
    "view": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListMergeRequestTemplates/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  auto_extract_mr_title
    integer    **参数解释：**
    自动提取合并请求标题
    0：不提取
    1：提取提交信息
    2：提取e2e单标题
  created_at
    string    **参数解释：**
    创建时间。
  creator
    string    -
  creator.id
    integer    **参数解释：**
    用户id。
  creator.name
    string    **参数解释：**
    用户名称。
  creator.username
    string    **参数解释：**
    用户名。
  creator.avatar_path
    string    用户头像路径
  creator.avatar_url
    string    用户头像url
  creator.email
    string    用户邮箱
  creator.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  creator.name_cn
    string    用户中文名称
  creator.nick_name
    string    用户昵称
  creator.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  creator.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  creator.tenant_name
    string    租户名称
  creator.web_url
    string    用户个人首页
  description
    string    **参数解释：**
    描述
  id
    integer    **参数解释：**
    合并请求模板主键id
  is_default
    boolean    **参数解释：**
    是否设置为默认模板
  is_wip
    boolean    **参数解释：**
    是否在标题中添加[WIP]
  merge_request_title
    string    **参数解释：**
    合并请求标题（不自动提取合并请求标题时生效）
  template_name
    string    **参数解释：**
    模板名称
  updated_at
    string    **参数解释：**
    更新时间。
  from
    string    -
  from.group_id
    integer    **参数解释：**
    代码组id，不来源于代码组时为null。
  from.path
    string    **参数解释：**
    设置来源的url链接，点击可跳转到项目、代码组或仓库的和并请求模板设置。
  from.project_id
    string    **参数解释：**
    项目id，不来源于项目时为null。
  from.repository_id
    integer    **参数解释：**
    仓库id，不来源于仓库时为null。
  from.type
    string    **参数解释：**
    repository: 设置来自于仓库
    group: 设置继承自代码组
    project: 设置继承自项目
  repository_id
    integer    **参数解释：**
    仓库id。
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
    "from": null,
    "id": 2278,
    "is_default": true,
    "is_wip": true,
    "merge_request_title": "title",
    "repository_id": 2111987241,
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
