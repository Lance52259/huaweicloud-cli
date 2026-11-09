# ListDiscussionTemplates

获取检视意见模板列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/discussion/templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --is_default
    optional    boolean    query    **参数解释：**
    是否返回默认模板。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo ListDiscussionTemplates/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListDiscussionTemplates/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "is_default": true,
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo ListDiscussionTemplates/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    **参数解释：**
    检视意见模板主键id。
  [N].template_name
    string    **参数解释：**
    模板名称。
  [N].description
    string    **参数解释：**
    描述。
  [N].assignee_id
    integer    **参数解释：**
    默认指派人。
  [N].categories
    string    **参数解释：**
    意见分类key。
  [N].categories_en
    string    **参数解释：**
    意见分类英文。
  [N].categories_cn
    string    **参数解释：**
    意见分类中文。
  [N].modules.[N]
    array<string>    **参数解释：**
    检视意见模块。
  [N].review_severity
    string    **参数解释：**
    严重程度key。
  [N].is_default
    boolean    **参数解释：**
    是否设置为默认模板。
  [N].creator_id
    integer    **参数解释：**
    模板作者id。
  [N].created_at
    string    **参数解释：**
    创建时间。
  [N].updated_at
    string    **参数解释：**
    更新时间。
  [N].creator.id
    integer    **参数解释：**
    用户id。
  [N].creator.name
    string    **参数解释：**
    用户名称。
  [N].creator.username
    string    **参数解释：**
    用户名。
  [N].creator.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  [N].creator.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  [N].creator.avatar_url
    string    用户头像url
  [N].creator.avatar_path
    string    用户头像路径
  [N].creator.email
    string    用户邮箱
  [N].creator.name_cn
    string    用户中文名称
  [N].creator.web_url
    string    用户个人首页
  [N].creator.nick_name
    string    用户昵称
  [N].creator.tenant_name
    string    租户名称
  [N].creator.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  [N].assignee.id
    integer    **参数解释：**
    用户id。
  [N].assignee.name
    string    **参数解释：**
    用户名称。
  [N].assignee.username
    string    **参数解释：**
    用户名。
  [N].assignee.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  [N].assignee.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  [N].assignee.avatar_url
    string    用户头像url
  [N].assignee.avatar_path
    string    用户头像路径
  [N].assignee.email
    string    用户邮箱
  [N].assignee.name_cn
    string    用户中文名称
  [N].assignee.web_url
    string    用户个人首页
  [N].assignee.nick_name
    string    用户昵称
  [N].assignee.tenant_name
    string    租户名称
  [N].assignee.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "assignee": {
      "avatar_url": null,
      "email": "liujian@example.com",
      "id": 9124,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "beta_dv",
      "state": "active",
      "tenant_name": "example_name",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c",
      "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "assignee_id": 9124,
    "categories": "realize",
    "categories_en": "Algorithm",
    "categories_zh": "算法实现",
    "created_at": "2025-06-12T14:56:09.057+08:00",
    "creator": {
      "avatar_url": null,
      "email": "liujian@example.com",
      "id": 9124,
      "name": "example_name",
      "name_cn": "example_name",
      "nick_name": "beta_dv",
      "state": "active",
      "tenant_name": "example_name",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c",
      "web_url": "https://example.com/c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "creator_id": 9124,
    "description": "描述",
    "id": 11107,
    "is_default": false,
    "modules": null,
    "review_severity": "suggestion",
    "template_name": "template",
    "updated_at": "2025-06-12T14:56:09.057+08:00"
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
