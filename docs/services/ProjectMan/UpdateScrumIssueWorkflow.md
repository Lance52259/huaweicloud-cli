# UpdateScrumIssueWorkflow

工作项状态流转。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v2/workitem/issue-flowage`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --assigned_to_id
    optional    string    body    **参数解释：**
    模块的负责人id，通过[获取指定项目的成员用户列表](ListProjectMembersV4.xml)接口获取，响应消息体中的**user_id**字段的值就是模块的负责人id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --id
    optional    integer    body    **参数解释：**
    工作项id，可通过[高级查询工作项](ListIssuesV4.xml)接口获取，响应消息体中的**id**字段的值就是工作项id。
    **约束限制：**
    长度在1位到10位之间的纯数字。
    **取值范围：**
    最小长度：1，最大长度：10。
    **默认取值：**
    不涉及。
  --notes
    optional    string    body    **参数解释：**
    与日志记录相关的备注或注释。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --projectUUId
    optional    string    body    **参数解释**：
    项目的32位uuid，项目唯一标识，通过[查询项目列表](ListProjectsV4.xml)接口获取，响应消息体中的**project_id**字段的值就是项目ID。
    **约束限制**：
    32位的数字和字母组成的字符串。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --status_id
    optional    integer    body    **参数解释**：
    状态id。
    **约束限制**：
    不涉及。
    **取值范围**：
    1（新建）
    2（进行中）
    3（已解决）
    4（测试中）
    5（已关闭）
    6（已拒绝）。
    **默认取值**：
    不涉及。
  --type
    optional    string    body    **参数解释：**
    项目状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    scrum。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan UpdateScrumIssueWorkflow --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan UpdateScrumIssueWorkflow --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "assigned_to_id": 233087,
    "id": 69912481,
    "notes": "",
    "projectUUId": "056848ae18f2406a992ed3aff704a7e1",
    "status_id": 2,
    "type": "scrum"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan UpdateScrumIssueWorkflow --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.issue.updated_on
    string    **参数解释：**
    工作项的更新日期。时间戳格式（示例：1839340800000） 。
    **取值范围：**
    不涉及。
  result.issue.story_point.id
    integer    **参数解释：**
    故事点id。
    **取值范围：**
    不涉及。
  result.issue.story_point.name
    string    **参数解释：**
    故事点名称。
    **取值范围：**
    不涉及。
  result.issue.subject
    string    **参数解释：**
    工作项的负责者。
    **取值范围：**
    不涉及。
  result.issue.project.project_num_id
    integer    devcloud项目的数字id
  result.issue.project.project_id
    string    devcloud项目的32位id
  result.issue.project.name
    string    项目名称
  result.issue.project.description
    string    项目描述
  result.issue.project.created_time
    integer    项目创建时间
  result.issue.project.updated_time
    integer    项目更新时间
  result.issue.project.project_code
    string    项目代号
  result.issue.project.region
    string    区域region
  result.issue.project.is_archived
    boolean    是否归档
  result.issue.project.type
    string    项目类型
  result.issue.project.creator.gender
    string    性别
  result.issue.project.creator.user_id
    string    用户uuid
  result.issue.project.creator.user_name
    string    用户名
  result.issue.project.creator.nick_name
    string    昵称
  result.issue.project.creator.domain_id
    string    租户uuid
  result.issue.project.creator.domain_name
    string    租户名
  result.issue.isParent
    boolean    **参数解释：**
    是否有子工作项。
    **取值范围：**
    true（有子工作项）
    false（没有子工作项）
  result.issue.done_ratio
    integer    **参数解释：**
    工作项完成度。
    **取值范围：**
    不涉及。
  result.issue.findReleaseDev
    string    **参数解释：**
    发布人 。
    **取值范围：**
    不涉及。
  result.issue.tracker.name
    string    **参数解释：**
    类型名称。
    **取值范围：**
    - Task。
    - Bug。
    - Epic。
    - Feature。
    - Story。
  result.issue.tracker.id
    integer    **参数解释：**
    类型id。
    **取值范围：**
    2（任务/Task）
    3（缺陷/Bug）
    5（Epic）
    6（Feature）
    7（Story）
  result.issue.id
    integer    **参数解释：**
    工作项列表id。
    **取值范围：**
    不涉及。
  result.issue.start_date
    string    **参数解释：**
    工作项的开始日期。时间戳格式（示例：1839340800000）。
    **取值范围：**
    不涉及。
  result.issue.assigned_to.firstName
    string    **参数解释：**
    用户名。
    **取值范围：**
    不涉及。
  result.issue.assigned_to.lastName
    string    **参数解释：**
    用户姓名。
    **取值范围：**
    不涉及。
  result.issue.assigned_to.identifier
    string    **参数解释：**
    用户32位uuid。
    **取值范围：**
    不涉及。
  result.issue.assigned_to.image_id
    string    **参数解释：**
    用户头像id。
    **取值范围：**
    不涉及。
  result.issue.assigned_to.assignedNickName
    string    **参数解释：**
    用户昵称。
    **取值范围：**
    不涉及。
  result.issue.assigned_to.name
    string    **参数解释：**
    用户名。
    **取值范围：**
    不涉及。
  result.issue.assigned_to.id
    integer    **参数解释：**
    用户数字id。
    **取值范围：**
    不涉及。
  result.issue.status_attribute.id
    string    **参数解释：**
    项目id。
    **取值范围：**
    不涉及。
  result.issue.status_attribute.name
    string    **参数解释：**
    名称。
    **取值范围：**
    不涉及。
  result.issue.severity.name
    string    **参数解释：**
    工作项的重要程度。
    **取值范围：**
    - 关键
    - 重要
    - 一般
    - 提示
  result.issue.severity.id
    integer    **参数解释：**
    重要程度id。
    **取值范围：**
    10 （关键）
    11 （重要）
    12 （一般）
    13 （提示）
  result.issue.releaseDev
    string    **参数解释：**
    工作项发布版本号。
    **取值范围：**
    不涉及。
  result.issue.author.firstName
    string    **参数解释：**
    用户名称。
    **取值范围：**
    不涉及。
  result.issue.author.lastName
    string    **参数解释：**
    用户姓名。
    **取值范围：**
    不涉及。
  result.issue.author.identifier
    string    **参数解释：**
    作者唯一标识。
    **取值范围：**
    不涉及。
  result.issue.author.image_id
    string    **参数解释：**
    用户头像id。
    **取值范围：**
    不涉及。
  result.issue.author.authorNickName
    string    **参数解释：**
    用户昵称。
    **取值范围：**
    不涉及。
  result.issue.author.name
    string    **参数解释：**
    带租户信息的用户名（租户名称_用户名）。
    **取值范围：**
    不涉及。
  result.issue.author.id
    integer    **参数解释：**
    用户id。
    **取值范围：**
    不涉及。
  result.issue.module
    object    **参数解释：**
    工作项的模块。
    **取值范围：**
    不涉及。
  result.issue.due_date
    string    **参数解释：**
    工作项的截止日期，时间戳格式（示例：1839340800000）。
    **取值范围：**
    不涉及。
  result.issue.expected_work_hours
    integer    **参数解释：**
    工作项的预计工时(单位：人时)。
    **取值范围：**
    不涉及。
  result.issue.priority.name
    string    **参数解释：**
    工作项的优先级。
    **取值范围：**
    - 低。
    - 中。
    - 高。
  result.issue.priority.id
    integer    **参数解释：**
    优先级id 。
    **取值范围：**
    1（低）
    2（中）
    3（高）
  result.issue.actual_work_hours
    integer    **参数解释：**
    工作项的实际工时（单位：人/时）。
    **取值范围：**
    不涉及。
  result.issue.is_watcher
    boolean    **参数解释：**
    是否关注 。
    **取值范围：**
    true（是）
    false（不是）
  result.issue.deleted
    boolean    **参数解释：**
    是否删除 。
    **取值范围：**
    true（是）
    false（不是）
  result.issue.fixed_version
    object    **参数解释：**
    问题解决版本。
    **取值范围：**
    不涉及。
  result.issue.is_archived
    boolean    **参数解释：**
    是否归档。
    **取值范围：**
    true（是）
    false（不是）
  result.issue.created_on
    string    **参数解释：**
    工作项的创建时间，时间戳格式（示例：1839340800000）。
    **取值范围：**
    不涉及。
  result.issue.domain
    object    **参数解释：**
    工作项的领域 。
    **取值范围：**
    不涉及。
  result.issue.developer
    object    **参数解释：**
    工作项的开发人员。
    **取值范围：**
    不涉及。
  result.issue.closeder
    object    **参数解释：**
    关闭人员。
    **取值范围：**
    不涉及。
  result.issue.position
    string    **参数解释：**
    工作项在列表的展示位置 。
    **取值范围：**
    不涉及。
  result.issue.closed_flag
    integer    **参数解释：**
    关闭标志 。
    **取值范围：**
    0（打开）
    1（关闭）
  result.issue.assigned_cc_user
    string    **参数解释：**
    工作项的抄送人。
    **取值范围：**
    不涉及。
  result.issue.custom_value_new
    object    **参数解释：**
    自定义字段。
    **取值范围：**
    不涉及。
  result.issue.status.name
    string    **参数解释：**
    状态名称
    **取值范围：**
    新建
    进行中
    已解决
    测试中
    已关闭
    已拒绝
  result.issue.status.id
    integer    **参数解释：**
    状态id。
    **取值范围：**
    1（新建）
    2（进行中）
    3（已解决）
    4（测试中）
    5（ 已关闭）
    6（已拒绝）
  status
    string    **参数解释：**
    工作项状态流转的返回状态。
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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.02174103",
  "error_msg": "无操作权限"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
