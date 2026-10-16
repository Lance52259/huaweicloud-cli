# BatchDeleteScrumWorkitem

批量删除工作项。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v2/workitem/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --issue_ids
    optional    string    body    **参数解释：**
    工作项id，可通过[高级查询工作项](ListIssuesV4.xml)接口获取，响应消息体中的**id**字段的值就是工作项id。
    **约束限制：**
    长度在1位到10位之间的纯数字。
    **取值范围：**
    最小长度：1，最大长度：10。
    **默认取值：**
    不涉及。
  --project_id
    optional    string    body    **参数解释**：
    项目的32位uuid，项目唯一标识，通过[查询项目列表](ListProjectsV4.xml)接口获取，响应消息体中的**project_id**字段的值就是项目ID。
    **约束限制**：
    32位的数字和字母组成的字符串。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud ProjectMan BatchDeleteScrumWorkitem --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.delete_issue.del_issue_id.[N]
    array<integer>    **参数解释：**
    删除的工作项id。
    **取值范围：**
    不涉及。
  result.delete_issue.del_issue.[N].id
    integer    **参数解释：**
    工作项id。
    **取值范围：**
    不涉及。
  result.delete_issue.del_issue.[N].tracker_id
    integer    **参数解释：**
    工作项类型。
    **取值范围：**
    2（任务/Task）
    3（缺陷/Bug）
    5（Epic）
    6（Feature）
    7（Story）
  result.delete_issue.del_issue.[N].subject
    string    **参数解释：**
    工作项名称 。
    **取值范围：**
    不涉及。
  result.delete_issue.del_issue.[N].status_id
    integer    **参数解释：**
    工作项状态id 。
    **取值范围：**
    不涉及。
  result.delete_issue.del_issue.[N].done_ratio
    integer    **参数解释：**
    工作项完成度。
    **取值范围：**
    不涉及。
  result.delete_issue.del_issue.[N].expected_work_hours
    integer    **参数解释：**
    预计工时(单位：人时)。
    **取值范围：**
    不涉及。
  result.delete_issue.del_issue.[N].actual_work_hours
    integer    **参数解释：**
    实际工时(单位：人时)。
    **取值范围：**
    不涉及。
  result.delete_issue.del_issue.[N].deleted
    boolean    **参数解释：**
    是否完成删除。
    **取值范围：**
    0（未删除）
    1（已删除）
  result.delete_issue.del_issue.[N].is_archived
    boolean    **参数解释：**
    是否归档。
    **取值范围：**
    0（未归档）
    1（已归档）
  status
    string    **参数解释：**
    返回状态。
    **取值范围：**
    success：删除成功。
    error：删除失败。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "string",
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
