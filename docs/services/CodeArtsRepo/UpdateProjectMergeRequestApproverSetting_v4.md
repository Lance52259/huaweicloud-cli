# UpdateProjectMergeRequestApproverSetting

更新项目合并请求审核设置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/projects/{{project_id}}/approver-settings/{{setting_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --setting_id
    required    integer    path    **参数解释：**
    合并请求审核设置id。
  --append_approver_ids.[N]
    optional    array<integer>    body    追加审核人用户id列表
  --append_reviewer_ids.[N]
    optional    array<integer>    body    追加检视人人用户id列表
  --approval_required_approvers
    optional    integer    body    最小审核人数
  --approval_required_reviewers
    optional    integer    body    最小检视人数
  --approver_ids.[N]
    optional    array<integer>    body    审核人用户id列表
  --approvers_from_project
    optional    boolean    body    是否开启仅能从以下审核/检视人中追加审核人/检视人
  --assignee_ids.[N]
    optional    array<integer>    body    合并人用户id列表
  --is_use_approval
    optional    boolean    body    为false时，“最小检视人数”，“最小审核人数”，“重新推送代码时重置审核人”，“重新推送代码时重置检视人”，“仅能从以下审核人/检视人中追加审核人/检视人”置为默认
  --only_merge_when_pipeline_pass
    optional    boolean    body    是否开启流水线门禁
  --reset_approvals_on_push
    optional    boolean    body    推送时是否重置审核门禁状态
  --reset_reviewers_on_push
    optional    boolean    body    推送时是否重置检视门禁状态
  --reviewer_ids.[N]
    optional    array<integer>    body    检视人用户id列表
  --target
    optional    string    body    配置分支，可使用*作为通配符使用，如：dev* 指以dev开头的所有分支
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo UpdateProjectMergeRequestApproverSetting/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateProjectMergeRequestApproverSetting/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "append_approver_ids": [
      {}
    ],
    "append_reviewer_ids": [
      {}
    ],
    "approval_required_approvers": 1,
    "approval_required_reviewers": 1,
    "approver_ids": [
      {}
    ],
    "approvers_from_project": true,
    "assignee_ids": [
      {}
    ],
    "is_use_approval": true,
    "only_merge_when_pipeline_pass": true,
    "reset_approvals_on_push": true,
    "reset_reviewers_on_push": true,
    "reviewer_ids": [
      {}
    ],
    "target": "value"
  },
  "path": {
    "project_id": "value",
    "setting_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo UpdateProjectMergeRequestApproverSetting/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
