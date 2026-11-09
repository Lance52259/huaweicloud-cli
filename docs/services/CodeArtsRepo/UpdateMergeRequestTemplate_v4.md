# UpdateMergeRequestTemplate

更新合并请求模板

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/repositories/{{repository_id}}/merge-requests/template/{{template_id}}`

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
  --template_id
    required    integer    path    **参数解释：**
    合并请求模板id。
  --template_name
    required    string    body    **参数解释：**
    模板名称
  --auto_extract_mr_title
    optional    integer    body    **参数解释：**
    自动提取合并请求标题
    0：不提取
    1：提取提交信息
    2：提取e2e单标题
  --description
    optional    string    body    **参数解释：**
    描述
  --is_default
    optional    boolean    body    **参数解释：**
    是否设置为默认模板
  --is_wip
    optional    boolean    body    **参数解释：**
    是否在标题中添加[WIP]
  --merge_request_title
    optional    string    body    **参数解释：**
    合并请求标题（不自动提取合并请求标题时生效）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo UpdateMergeRequestTemplate/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateMergeRequestTemplate/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auto_extract_mr_title": 0,
    "description": "string",
    "is_default": true,
    "is_wip": true,
    "merge_request_title": "string",
    "template_name": "string"
  },
  "path": {
    "repository_id": 1,
    "template_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo UpdateMergeRequestTemplate/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    **参数解释：**
    合并请求模板主键id
  description
    string    **参数解释：**
    描述
  created_at
    string    **参数解释：**
    创建时间。
  updated_at
    string    **参数解释：**
    更新时间。
  template_name
    string    **参数解释：**
    模板名称
  merge_request_title
    string    **参数解释：**
    合并请求标题（不自动提取合并请求标题时生效）
  is_default
    boolean    **参数解释：**
    是否设置为默认模板
  is_wip
    boolean    **参数解释：**
    是否在标题中添加[WIP]
  auto_extract_mr_title
    integer    **参数解释：**
    自动提取合并请求标题
    0：不提取
    1：提取提交信息
    2：提取e2e单标题
  creator.id
    integer    **参数解释：**
    用户id。
  creator.name
    string    **参数解释：**
    用户名称。
  creator.username
    string    **参数解释：**
    用户名。
  creator.state
    string    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  creator.service_license_status
    integer    服务级权限状态 0：停用 1：启用
  creator.avatar_url
    string    用户头像url
  creator.avatar_path
    string    用户头像路径
  creator.email
    string    用户邮箱
  creator.name_cn
    string    用户中文名称
  creator.web_url
    string    用户个人首页
  creator.nick_name
    string    用户昵称
  creator.tenant_name
    string    租户名称
  creator.error_message
    string    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  repository_id
    integer    **参数解释：**
    仓库id。
  from.path
    string    **参数解释：**
    设置来源的url链接，点击可跳转到项目、代码组或仓库的和并请求模板设置。
  from.type
    string    **参数解释：**
    repository: 设置来自于仓库
    group: 设置继承自代码组
    project: 设置继承自项目
  from.repository_id
    integer    **参数解释：**
    仓库id，不来源于仓库时为null。
  from.group_id
    integer    **参数解释：**
    代码组id，不来源于代码组时为null。
  from.project_id
    string    **参数解释：**
    项目id，不来源于项目时为null。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
