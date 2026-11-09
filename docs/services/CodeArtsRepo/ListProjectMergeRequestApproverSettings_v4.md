# ListProjectMergeRequestApproverSettings

获取项目合并请求审核设置列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/approver-settings`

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
```

## 请求示例

```bash
hcloud CodeArtsRepo ListProjectMergeRequestApproverSettings/v4 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    **参数解释：**
     设置主键id。
  [N].target
    string    **参数解释：**
     分支，可使用*作为通配符使用，如：dev* 指以dev开头的所有分支
  [N].target_type
    string    设置类型，当前仅开放branch类型
  [N].is_use_approval
    boolean    是否为审核模式，审核模式：true 评分模式：false
  [N].approval_required_reviewers
    integer    最小检视人数
  [N].approval_required_approvers
    integer    最小审核人数
  [N].reset_approvals_on_push
    boolean    推送时是否重置审核门禁状态
  [N].reset_reviewers_on_push
    boolean    推送时是否重置检视门禁状态
  [N].approvers_from_project
    boolean    是否开启仅能从以下审核/检视人中追加审核人/检视人
  [N].append_reviewer_ids.[N]
    array<integer>    追加检视人id列表
  [N].append_reviewers.[N]
    array<object>    用户信息
  [N].append_approver_ids.[N]
    array<integer>    追加审核人id列表
  [N].append_approvers.[N]
    array<object>    用户信息
  [N].only_merge_when_pipeline_pass
    boolean    是否开启流水线门禁
  [N].assignee_ids.[N]
    array<integer>    合并人id列表
  [N].assignees.[N]
    array<object>    用户信息
  [N].approver_ids.[N]
    array<integer>    审核人id列表
  [N].approvers.[N]
    array<object>    用户信息
  [N].reviewer_ids.[N]
    array<integer>    检视人id列表
  [N].reviewers.[N]
    array<object>    用户信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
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
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CH.00405011",
  "error_msg": "错误请求"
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
