# UpdateMergeRequestSetting

更新仓库合并请求设置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`PUT /v4/repositories/{{repository_id}}/merge-requests/setting`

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
  --add_notes_after_merged
    optional    boolean    body    **参数解释：**
    允许合并请求合并或关闭后继续做代码检视和评论
  --auto_squash_merge
    optional    boolean    body    **参数解释：**
    新建合并请求，默认开启Squash合并
  --can_force_merge
    optional    boolean    body    **参数解释：**
    允许仓库管理员及项目经理强制合入
  --can_reopen
    optional    boolean    body    **参数解释：**
    不能重新打开一个已经关闭的合并请求
  --delete_source_branch_when_merged
    optional    boolean    body    **参数解释：**
    新建合并请求，默认开启合并后删除源分支
  --disable_approve_by_self
    optional    boolean    body    **参数解释：**
    禁止审核自己创建的合并请求
  --disable_merge_by_self
    optional    boolean    body    **参数解释：**
    禁止合入自己创建的合并请求
  --disable_review_by_self
    optional    boolean    body    **参数解释：**
    禁止检视自己创建的合并请求
  --disable_squash_merge
    optional    boolean    body    **参数解释：**
    禁止Squash合并（合入MR时禁止Squash合并）
  --enable_custom_evaluation
    optional    boolean    body    **参数解释：**
    启用MR自定义评价维度分类（MR评价设置）
  --evaluation_merge_gate
    optional    boolean    body    **参数解释：**
    是否将星级评价作为合入门禁
  --evaluation_role
    optional    integer    body    **参数解释：**
    是否将星级评价作为合入门禁-参与星级评价角色。
    29：勾选开发者
    30：勾选开发者，Committer
    35：勾选Committer
    40：都不勾选
  --evaluation_types.[N]
    optional    array<string>    body    **参数解释：**
    评价维度（MR评价设置）
  --mark_auto_merged_mr_as_closed
    optional    boolean    body    **参数解释：**
    是否将自动合并的MR状态标记为关闭状态
  --merge_method
    optional    string    body    **参数解释：**
    合并模式。
    merge：通过 Merge Commit 合并
    rebase_merge：通过 Merge Commit 合并(记录半线性历史)
    ff：Fast-forward 合并
  --merged_commit_author
    optional    string    body    **参数解释：**
    merged_by：使用MR合入者生成Merge Commit
    created_by：使用MR创建者生成Merge Commit
  --must_relate_issue
    optional    boolean    body    **参数解释：**
    必须与CodeArts Req关联
  --need_all_issues_check_passed
    optional    boolean    body    **参数解释：**
    必须与CodeArts Req关联-所有E2E单号校验必须通过
  --need_relate_issue_branches
    optional    string    body    **参数解释：**
    必须与CodeArts Req关联-选择目标分支配置合并请求策略(分支以逗号分支的字符串)
  --only_allow_merge_if_all_discussions_are_resolved
    optional    boolean    body    **参数解释：**
    评审问题全部解决才能合入
  --only_allow_merge_if_vote_bigger_than
    optional    integer    body    **参数解释：**
    打分模式最低合入分数。
  --only_allow_one_issue_check_passed
    optional    boolean    body    **参数解释：**
    只能关联一个单号
  --only_assignee_can_merge
    optional    boolean    body    **参数解释：**
    仅合并人可合并合并请求。
  --review_mode
    optional    string    body    **参数解释：**
    合入模式
  --squash_merge_with_no_merge_commit
    optional    boolean    body    **参数解释：**
    Squash合并不产生Merge节点
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsRepo UpdateMergeRequestSetting/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo UpdateMergeRequestSetting/v4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "add_notes_after_merged": true,
    "auto_squash_merge": true,
    "can_force_merge": true,
    "can_reopen": true,
    "delete_source_branch_when_merged": true,
    "disable_approve_by_self": true,
    "disable_merge_by_self": true,
    "disable_review_by_self": true,
    "disable_squash_merge": true,
    "enable_custom_evaluation": true,
    "evaluation_merge_gate": true,
    "evaluation_role": 29,
    "evaluation_types": [
      {}
    ],
    "mark_auto_merged_mr_as_closed": true,
    "merge_method": "merge",
    "merged_commit_author": "merged_by",
    "must_relate_issue": true,
    "need_all_issues_check_passed": true,
    "need_relate_issue_branches": "string",
    "only_allow_merge_if_all_discussions_are_resolved": true,
    "only_allow_merge_if_vote_bigger_than": 0,
    "only_allow_one_issue_check_passed": true,
    "only_assignee_can_merge": true,
    "review_mode": "approval",
    "squash_merge_with_no_merge_commit": true
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsRepo UpdateMergeRequestSetting/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    **参数解释：**
    主键id
  disable_merge_by_self
    boolean    **参数解释：**
    禁止合入自己创建的合并请求
  disable_approve_by_self
    boolean    **参数解释：**
    禁止审核自己创建的合并请求
  disable_review_by_self
    boolean    **参数解释：**
    禁止检视自己创建的合并请求
  created_at
    string    **参数解释：**
    创建时间。
  updated_at
    string    **参数解释：**
    更新时间。
  can_force_merge
    boolean    **参数解释：**
    允许仓库管理员及项目经理强制合入
  disable_squash_merge
    boolean    **参数解释：**
    禁止Squash合并（合入MR时禁止Squash合并）
  must_relate_issue
    boolean    **参数解释：**
    必须与CodeArts Req关联
  need_relate_issue_branches
    string    **参数解释：**
    必须与CodeArts Req关联-选择目标分支配置合并请求策略(分支以逗号分支的字符串)
  need_all_issues_check_passed
    boolean    **参数解释：**
    必须与CodeArts Req关联-所有E2E单号校验必须通过
  review_mode
    string    **参数解释：**
    合入模式
  add_notes_after_merged
    boolean    **参数解释：**
    允许合并请求合并或关闭后继续做代码检视和评论
  merged_commit_author
    string    **参数解释：**
    merged_by：使用MR合入者生成Merge Commit
    created_by：使用MR创建者生成Merge Commit
  evaluation_role
    integer    **参数解释：**
    是否将星级评价作为合入门禁-参与星级评价角色。
    29：勾选开发者
    30：勾选开发者，Committer
    35：勾选Committer
    40：都不勾选
  evaluation_merge_gate
    boolean    **参数解释：**
    是否将星级评价作为合入门禁
  mark_auto_merged_mr_as_closed
    boolean    **参数解释：**
    是否将自动合并的MR状态标记为关闭状态
  delete_source_branch_when_merged
    boolean    **参数解释：**
    新建合并请求，默认开启合并后删除源分支
  auto_squash_merge
    boolean    **参数解释：**
    新建合并请求，默认开启Squash合并
  squash_merge_with_no_merge_commit
    boolean    **参数解释：**
    Squash合并不产生Merge节点
  only_allow_one_issue_check_passed
    boolean    **参数解释：**
    只能关联一个单号
  enable_custom_evaluation
    boolean    **参数解释：**
    启用MR自定义评价维度分类（MR评价设置）
  evaluation_types.[N].id
    integer    **参数解释：**
    自定义评价主键id
  evaluation_types.[N].name
    string    **参数解释：**
    自定义评价名称
  can_reopen
    boolean    **参数解释：**
    不能重新打开一个已经关闭的合并请求
  only_allow_merge_if_all_discussions_are_resolved
    boolean    **参数解释：**
    评审问题全部解决才能合入
  merge_method
    string    **参数解释：**
    合并模式。
    merge：通过 Merge Commit 合并
    rebase_merge：通过 Merge Commit 合并(记录半线性历史)
    ff：Fast-forward 合并
  only_allow_merge_if_vote_bigger_than
    integer    **参数解释：**
    打分模式最低合入分数。
  only_assignee_can_merge
    boolean    **参数解释：**
    仅合并人和合并合并请求。
  repository_id
    integer    **参数解释：**
    仓库id。
  has_evaluation_permission
    boolean    **参数解释：**
    调用者是否有星级评价权限。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "add_notes_after_merged": false,
  "auto_squash_merge": true,
  "can_force_merge": false,
  "can_reopen": true,
  "created_at": "2025-02-25T19:44:44+08:00",
  "delete_source_branch_when_merged": false,
  "disable_approve_by_self": false,
  "disable_merge_by_self": false,
  "disable_review_by_self": false,
  "disable_squash_merge": false,
  "enable_custom_evaluation": true,
  "evaluation_merge_gate": true,
  "evaluation_role": 35,
  "evaluation_types": [
    {
      "id": 32,
      "name": "a"
    },
    {
      "id": 33,
      "name": "b"
    }
  ],
  "has_evaluation_permission": null,
  "id": 3223015,
  "mark_auto_merged_mr_as_closed": false,
  "merge_method": "ff",
  "merged_commit_author": "created_by",
  "must_relate_issue": false,
  "need_all_issues_check_passed": false,
  "need_relate_issue_branches": null,
  "only_allow_merge_if_all_discussions_are_resolved": false,
  "only_allow_merge_if_vote_bigger_than": 0,
  "only_allow_one_issue_check_passed": false,
  "only_assignee_can_merge": true,
  "repository_id": 2111987241,
  "review_mode": "vote",
  "squash_merge_with_no_merge_commit": false,
  "updated_at": "2025-02-25T20:07:32+08:00"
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
