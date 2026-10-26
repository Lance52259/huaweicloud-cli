# UpdateMergeRequestApproverSetting

更新合并请求审核设置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/repositories/{{repository_id}}/approver-settings/{{setting_id}}`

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
  --setting_id
    required    integer    path    **参数解释：**
    合并请求审核设置id。
  --append_approver_ids.[N]
    optional    array<integer>    body    追加审核人id列表
  --append_approvers.[N]
    optional    object    body    追加审核人实体列表
  --append_approvers.[N].avatar_path
    optional    string    body    用户头像路径
  --append_approvers.[N].avatar_url
    optional    string    body    用户头像url
  --append_approvers.[N].email
    optional    string    body    用户邮箱
  --append_approvers.[N].error_message
    optional    string    body    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  --append_approvers.[N].id
    optional    integer    body    **参数解释：**
    用户id。
  --append_approvers.[N].name
    optional    string    body    **参数解释：**
    用户名称。
  --append_approvers.[N].name_cn
    optional    string    body    用户中文名称
  --append_approvers.[N].nick_name
    optional    string    body    用户昵称
  --append_approvers.[N].service_license_status
    optional    integer    body    服务级权限状态 0：停用 1：启用
  --append_approvers.[N].state
    optional    string    body    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  --append_approvers.[N].tenant_name
    optional    string    body    租户名称
  --append_approvers.[N].username
    optional    string    body    **参数解释：**
    用户名。
  --append_approvers.[N].web_url
    optional    string    body    用户个人首页
  --append_reviewer_ids.[N]
    optional    array<integer>    body    追加检视人id列表
  --append_reviewers.[N]
    optional    object    body    追加检视人实体列表
  --append_reviewers.[N].avatar_path
    optional    string    body    用户头像路径
  --append_reviewers.[N].avatar_url
    optional    string    body    用户头像url
  --append_reviewers.[N].email
    optional    string    body    用户邮箱
  --append_reviewers.[N].error_message
    optional    string    body    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  --append_reviewers.[N].id
    optional    integer    body    **参数解释：**
    用户id。
  --append_reviewers.[N].name
    optional    string    body    **参数解释：**
    用户名称。
  --append_reviewers.[N].name_cn
    optional    string    body    用户中文名称
  --append_reviewers.[N].nick_name
    optional    string    body    用户昵称
  --append_reviewers.[N].service_license_status
    optional    integer    body    服务级权限状态 0：停用 1：启用
  --append_reviewers.[N].state
    optional    string    body    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  --append_reviewers.[N].tenant_name
    optional    string    body    租户名称
  --append_reviewers.[N].username
    optional    string    body    **参数解释：**
    用户名。
  --append_reviewers.[N].web_url
    optional    string    body    用户个人首页
  --approval_required_approvers
    optional    integer    body    最小审核人数
  --approval_required_reviewers
    optional    integer    body    最小检视人数
  --approver_ids.[N]
    optional    array<integer>    body    审核人id列表
  --approvers.[N]
    optional    object    body    审核人实体列表
  --approvers.[N].avatar_path
    optional    string    body    用户头像路径
  --approvers.[N].avatar_url
    optional    string    body    用户头像url
  --approvers.[N].email
    optional    string    body    用户邮箱
  --approvers.[N].error_message
    optional    string    body    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  --approvers.[N].id
    optional    integer    body    **参数解释：**
    用户id。
  --approvers.[N].name
    optional    string    body    **参数解释：**
    用户名称。
  --approvers.[N].name_cn
    optional    string    body    用户中文名称
  --approvers.[N].nick_name
    optional    string    body    用户昵称
  --approvers.[N].service_license_status
    optional    integer    body    服务级权限状态 0：停用 1：启用
  --approvers.[N].state
    optional    string    body    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  --approvers.[N].tenant_name
    optional    string    body    租户名称
  --approvers.[N].username
    optional    string    body    **参数解释：**
    用户名。
  --approvers.[N].web_url
    optional    string    body    用户个人首页
  --approvers_from_project
    optional    boolean    body    是否开启仅能从以下审核/检视人中追加审核人/检视人
  --assignee_ids.[N]
    optional    array<integer>    body    合并人id列表
  --assignees.[N]
    optional    object    body    合并人实体列表
  --assignees.[N].avatar_path
    optional    string    body    用户头像路径
  --assignees.[N].avatar_url
    optional    string    body    用户头像url
  --assignees.[N].email
    optional    string    body    用户邮箱
  --assignees.[N].error_message
    optional    string    body    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  --assignees.[N].id
    optional    integer    body    **参数解释：**
    用户id。
  --assignees.[N].name
    optional    string    body    **参数解释：**
    用户名称。
  --assignees.[N].name_cn
    optional    string    body    用户中文名称
  --assignees.[N].nick_name
    optional    string    body    用户昵称
  --assignees.[N].service_license_status
    optional    integer    body    服务级权限状态 0：停用 1：启用
  --assignees.[N].state
    optional    string    body    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  --assignees.[N].tenant_name
    optional    string    body    租户名称
  --assignees.[N].username
    optional    string    body    **参数解释：**
    用户名。
  --assignees.[N].web_url
    optional    string    body    用户个人首页
  --id
    optional    string    body    **参数解释：**
     设置主键id。
  --is_use_approval
    optional    boolean    body    是否为审核模式，审核模式：true 评分模式：false
  --only_merge_when_pipeline_pass
    optional    boolean    body    是否开启流水线门禁
  --reset_approvals_on_push
    optional    boolean    body    推送时是否重置审核门禁状态
  --reset_reviewers_on_push
    optional    boolean    body    推送时是否重置检视门禁状态
  --reviewer_ids.[N]
    optional    array<integer>    body    检视人id列表
  --reviewers.[N]
    optional    object    body    检视人实体列表
  --reviewers.[N].avatar_path
    optional    string    body    用户头像路径
  --reviewers.[N].avatar_url
    optional    string    body    用户头像url
  --reviewers.[N].email
    optional    string    body    用户邮箱
  --reviewers.[N].error_message
    optional    string    body    **参数解释：**
    部分查询接口校验到传参里的用户权限不足或不存在时，返回该用户但该字段不为空用于提示。
  --reviewers.[N].id
    optional    integer    body    **参数解释：**
    用户id。
  --reviewers.[N].name
    optional    string    body    **参数解释：**
    用户名称。
  --reviewers.[N].name_cn
    optional    string    body    用户中文名称
  --reviewers.[N].nick_name
    optional    string    body    用户昵称
  --reviewers.[N].service_license_status
    optional    integer    body    服务级权限状态 0：停用 1：启用
  --reviewers.[N].state
    optional    string    body    **参数解释：**
    用户状态。
    **取值范围：**
    - active: 可用账户。
    - blocked: 被锁定用户。
    - error: 未查询到该用户。
  --reviewers.[N].tenant_name
    optional    string    body    租户名称
  --reviewers.[N].username
    optional    string    body    **参数解释：**
    用户名。
  --reviewers.[N].web_url
    optional    string    body    用户个人首页
  --target
    optional    string    body    **参数解释：**
     分支，可使用*作为通配符使用，如：dev* 指以dev开头的所有分支
  --target_type
    optional    string    body    设置类型，当前仅开放branch类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo UpdateMergeRequestApproverSetting/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateMergeRequestApproverSetting/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "append_approver_ids": [
      {}
    ],
    "append_approvers": [
      {
        "avatar_path": "value",
        "avatar_url": "value",
        "email": "value",
        "error_message": "value",
        "id": 1,
        "name": "value",
        "name_cn": "value",
        "nick_name": "value",
        "service_license_status": 1,
        "state": "value",
        "tenant_name": "value",
        "username": "value",
        "web_url": "value"
      }
    ],
    "append_reviewer_ids": [
      {}
    ],
    "append_reviewers": [
      {
        "avatar_path": "value",
        "avatar_url": "value",
        "email": "value",
        "error_message": "value",
        "id": 1,
        "name": "value",
        "name_cn": "value",
        "nick_name": "value",
        "service_license_status": 1,
        "state": "value",
        "tenant_name": "value",
        "username": "value",
        "web_url": "value"
      }
    ],
    "approval_required_approvers": 1,
    "approval_required_reviewers": 1,
    "approver_ids": [
      {}
    ],
    "approvers": [
      {
        "avatar_path": "value",
        "avatar_url": "value",
        "email": "value",
        "error_message": "value",
        "id": 1,
        "name": "value",
        "name_cn": "value",
        "nick_name": "value",
        "service_license_status": 1,
        "state": "value",
        "tenant_name": "value",
        "username": "value",
        "web_url": "value"
      }
    ],
    "approvers_from_project": true,
    "assignee_ids": [
      {}
    ],
    "assignees": [
      {
        "avatar_path": "value",
        "avatar_url": "value",
        "email": "value",
        "error_message": "value",
        "id": 1,
        "name": "value",
        "name_cn": "value",
        "nick_name": "value",
        "service_license_status": 1,
        "state": "value",
        "tenant_name": "value",
        "username": "value",
        "web_url": "value"
      }
    ],
    "id": "value",
    "is_use_approval": true,
    "only_merge_when_pipeline_pass": true,
    "reset_approvals_on_push": true,
    "reset_reviewers_on_push": true,
    "reviewer_ids": [
      {}
    ],
    "reviewers": [
      {
        "avatar_path": "value",
        "avatar_url": "value",
        "email": "value",
        "error_message": "value",
        "id": 1,
        "name": "value",
        "name_cn": "value",
        "nick_name": "value",
        "service_license_status": 1,
        "state": "value",
        "tenant_name": "value",
        "username": "value",
        "web_url": "value"
      }
    ],
    "target": "value",
    "target_type": "value"
  },
  "path": {
    "repository_id": 1,
    "setting_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo UpdateMergeRequestApproverSetting/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "append_approver_ids": [],
  "append_approvers": [],
  "append_reviewer_ids": [],
  "append_reviewers": [],
  "approval_required_approvers": 0,
  "approval_required_reviewers": 0,
  "approver_ids": [],
  "approvers": [],
  "approvers_from_project": false,
  "assignee_ids": [],
  "assignees": [],
  "id": 330,
  "is_use_approval": true,
  "only_merge_when_pipeline_pass": true,
  "reset_approvals_on_push": true,
  "reset_reviewers_on_push": true,
  "reviewer_ids": [],
  "reviewers": [],
  "target": "dev",
  "target_type": "branch"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CH.004403",
  "error_msg": "您没有操作权限，请升级权限后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
