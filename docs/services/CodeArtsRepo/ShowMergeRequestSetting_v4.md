# ShowMergeRequestSetting

获取仓库合并请求设置

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/setting`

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
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowMergeRequestSetting/v4 --cli-profile=profileName --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
