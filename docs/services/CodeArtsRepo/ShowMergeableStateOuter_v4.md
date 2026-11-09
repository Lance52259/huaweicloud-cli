# ShowMergeableStateOuter

获取合并请求的可合入状态。

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/mergeable-state-out`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --merge_request_iid
    required    integer    path    **参数解释：**
     合并请求 iid。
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
hcloud CodeArtsRepo ShowMergeableStateOuter/v4 --cli-profile=profileName --merge_request_iid=1 --repository_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  merge_request_id
    integer    **参数解释：**
    合并请求id。
  state
    boolean    **参数解释：**
    合并请求的可合入状态。
    **约束限制：**
    - true，可合入。
    - false，不可合入。
  conflict_passed
    boolean    **参数解释：**
    合并请求冲突门禁是否通过。
    **约束限制：**
    - true，不存在冲突。
    - false，存在冲突。
  non_ff_passed
    boolean    **参数解释：**
    合并请求是否需要变基。
    **约束限制：**
    - true，不需变基。
    - false，需要变基。
  merged_by_user_passed
    boolean    **参数解释：**
    对当前用户是否有合入当前合并请求的权限判断。
    **约束限制：**
    - true，有权限合入。
    - false，无权限合入。
  work_in_progress_passed
    boolean    **参数解释：**
    合并请求WIP门禁是否通过。
    **约束限制：**
    - true，非WIP状态。
    - false，WIP状态。
  resolve_discussion_passed
    boolean    **参数解释：**
    合并请求检视意见门禁是否通过。
    **约束限制：**
    - true，检视意见门禁通过。
    - false，检视意见门禁不通过。
  ci_state_passed
    boolean    **参数解释：**
    合并请求流水线门禁是否通过。
    **约束限制：**
    - true，合并请求流水线门禁通过。
    - false，合并请求流水线门禁不通过。
  merge_by_self_passed
    boolean    **参数解释：**
    对当前用户是否有合入自己创建的合并请求的判断。
    **约束限制：**
    - true，非自己创建的mr可以合入。
    - false，自己创建的mr不能合入。
  can_force_merge
    boolean    **参数解释：**
    当前用户是否可以强制合入当前合并请求。
    **约束限制：**
    - true，可以强制合入。
    - false，不能强制合入。
  vote_passed
    boolean    **参数解释：**
    合并请求评分门禁是否通过。
    **约束限制：**
    - true，评分门禁通过。
    - false，评分门禁不通过。
  e2e_check_passed
    boolean    **参数解释：**
    合并请求必须与CodeArts Req关联门禁是否通过。
    **约束限制：**
    - true，合并请求必须与CodeArts Req关联门禁通过。
    - false，合并请求必须与CodeArts Req关联门禁不通过。
  all_issues_passed
    boolean    **参数解释：**
    合并请求所有E2E单号校验必须通过门禁是否通过。
    **约束限制：**
    - true，合并请求所有E2E单号校验必须通过门禁通过。
    - false，合并请求所有E2E单号校验必须通过门禁不通过。
  only_one_issue_passed
    boolean    **参数解释：**
    合并请求只能关联一个单号门禁是否通过。
    **约束限制：**
    - true，合并请求只能关联一个单号门禁通过。
    - false，合并请求只能关联一个单号门禁不通过。
  approval_reviewers_required_passed
    boolean    **参数解释：**
    合并请求检视门禁是否通过。
    **约束限制：**
    - true，合并请求检视门禁通过。
    - false，合并请求检视门禁不通过。
  approval_approvers_required_passed
    boolean    **参数解释：**
    合并请求审核门禁是否通过。
    **约束限制：**
    - true，合并请求审核门禁通过。
    - false，合并请求审核门禁不通过。
  evaluation_passed
    boolean    **参数解释：**
    合并请求星级评价门禁是否通过。
    **约束限制：**
    - true，合并请求星级评价门禁通过。
    - false，合并请求星级评价门禁不通过。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "all_issues_passed": true,
  "approval_approvers_required_passed": true,
  "approval_reviewers_required_passed": true,
  "can_force_merge": true,
  "ci_state_passed": true,
  "conflict_passed": true,
  "e2e_check_passed": true,
  "evaluation_passed": true,
  "merge_by_self_passed": true,
  "merge_request_id": 1,
  "merged_by_user_passed": true,
  "non_ff_passed": true,
  "only_one_issue_passed": true,
  "resolve_discussion_passed": true,
  "state": true,
  "vote_passed": true,
  "work_in_progress_passed": true
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CH.00000002",
  "error_msg": "认证信息无法识别。"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CH.00402000",
  "error_msg": "该仓库不存在,请检查后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
