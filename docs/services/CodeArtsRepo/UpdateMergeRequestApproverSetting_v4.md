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
    optional    array<object>    body    用户信息
  --append_reviewer_ids.[N]
    optional    array<integer>    body    追加检视人id列表
  --append_reviewers.[N]
    optional    array<object>    body    用户信息
  --approval_required_approvers
    optional    integer    body    最小审核人数
  --approval_required_reviewers
    optional    integer    body    最小检视人数
  --approver_ids.[N]
    optional    array<integer>    body    审核人id列表
  --approvers.[N]
    optional    array<object>    body    用户信息
  --approvers_from_project
    optional    boolean    body    是否开启仅能从以下审核/检视人中追加审核人/检视人
  --assignee_ids.[N]
    optional    array<integer>    body    合并人id列表
  --assignees.[N]
    optional    array<object>    body    用户信息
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
    optional    array<object>    body    用户信息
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
      {}
    ],
    "append_reviewer_ids": [
      {}
    ],
    "append_reviewers": [
      {}
    ],
    "approval_required_approvers": 0,
    "approval_required_reviewers": 0,
    "approver_ids": [
      {}
    ],
    "approvers": [
      {}
    ],
    "approvers_from_project": true,
    "assignee_ids": [
      {}
    ],
    "assignees": [
      {}
    ],
    "id": "string",
    "is_use_approval": true,
    "only_merge_when_pipeline_pass": true,
    "reset_approvals_on_push": true,
    "reset_reviewers_on_push": true,
    "reviewer_ids": [
      {}
    ],
    "reviewers": [
      {}
    ],
    "target": "string",
    "target_type": "branch"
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

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
     设置主键id。
  target
    string    **参数解释：**
     分支，可使用*作为通配符使用，如：dev* 指以dev开头的所有分支
  target_type
    string    设置类型，当前仅开放branch类型
  is_use_approval
    boolean    是否为审核模式，审核模式：true 评分模式：false
  approval_required_reviewers
    integer    最小检视人数
  approval_required_approvers
    integer    最小审核人数
  reset_approvals_on_push
    boolean    推送时是否重置审核门禁状态
  reset_reviewers_on_push
    boolean    推送时是否重置检视门禁状态
  approvers_from_project
    boolean    是否开启仅能从以下审核/检视人中追加审核人/检视人
  append_reviewer_ids.[N]
    array<integer>    追加检视人id列表
  append_reviewers.[N]
    array<object>    用户信息
  append_approver_ids.[N]
    array<integer>    追加审核人id列表
  append_approvers.[N]
    array<object>    用户信息
  only_merge_when_pipeline_pass
    boolean    是否开启流水线门禁
  assignee_ids.[N]
    array<integer>    合并人id列表
  assignees.[N]
    array<object>    用户信息
  approver_ids.[N]
    array<integer>    审核人id列表
  approvers.[N]
    array<object>    用户信息
  reviewer_ids.[N]
    array<integer>    检视人id列表
  reviewers.[N]
    array<object>    用户信息
```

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
