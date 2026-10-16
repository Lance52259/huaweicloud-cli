# BatchUpdateScrumIssues

批量编辑工作项。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v2/workitem/issues`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --assigned_to_id
    optional    string    body    **参数解释：**
    模块的负责人数字id，通过[获取指定项目的成员用户列表](ListProjectMembersV4.xml)接口获取，响应消息体中的**user_num_id**字段的值就是模块的负责人数字id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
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
hcloud ProjectMan BatchUpdateScrumIssues --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.project.id
    integer    **参数解释：**
    项目数字id。
    **取值范围：**
    不涉及。
  result.project.identifier
    string    **参数解释：**
    项目uuid。
    **取值范围：**
    不涉及。
  result.project.total
    integer    **参数解释：**
    批量编辑工作项的总数。
    **取值范围：**
    不涉及。
  result.project.close
    integer    **参数解释：**
    项目是否关闭。
    **取值范围：**
    0（打开）
    1（关闭）
  result.project.role
    integer    **参数解释：**
    批量编辑数量。
    **取值范围：**
    不涉及。
  result.project.type
    string    **参数解释：**
    工作项类型。
    **取值范围：**
    scrum。
  result.project.archive
    boolean    **参数解释：**
    工作项是否归档。
    **取值范围：**
    true(归档)
    false(未归档)
  result.project.mem_count
    integer    **参数解释：**
    项目数量。
    **取值范围：**
    不涉及。
  result.journal_ids.[N]
    array<string>    **参数解释：**
    历史记录id。
    **取值范围：**
    不涉及。
  result.error_issues.[N]
    array<integer>    **参数解释：**
    编辑失败的工作项。
    **取值范围：**
    不涉及。
  result.versions_issues.[N]
    array<string>    **参数解释：**
    工作项的迭代版本。
    **取值范围：**
    不涉及。
  result.success_issues.[N]
    array<string>    **参数解释：**
    编辑成功的工作项。
    **取值范围：**
    不涉及。
  status
    string    **参数解释：**
    返回状态。
    **取值范围：**
    success：返回成功。
    error：返回失败。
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
