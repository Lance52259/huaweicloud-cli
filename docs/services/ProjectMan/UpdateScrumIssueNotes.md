# UpdateScrumIssueNotes

工作项添加评论。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v2/issues/update-issue-notes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --id
    required    string    body    **参数解释：**
    工作项id。
    **约束限制：**
    长度在1位到10位之间的纯数字。
    **取值范围：**
    最小长度：1，最大长度：10。
    **默认取值：**
    不涉及。
  --notes
    required    string    body    **参数解释：**
    工作项的URL编码后的评论内容。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --innerText
    optional    string    body    **参数解释：**
    工作项的评论内容。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --projectUUId
    optional    string    body    **参数解释**：
    项目的32位uuid。
    **约束限制**：
    由数字和英文组成的32字符串。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --type
    optional    string    body    **参数解释**：
    工作项所属项目类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    scrum。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan UpdateScrumIssueNotes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan UpdateScrumIssueNotes --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "id": "1",
    "innerText": "string",
    "notes": "string",
    "projectUUId": "5192de5eb435430c8cd41c6ae6028848",
    "type": "7,2,3"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan UpdateScrumIssueNotes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.issue.actual_work_hours
    number    **参数解释：**
    工作项的实际工时（单位：人/时）。
    **取值范围：**
    不涉及。
  result.issue.assigned_cc_user.[N].user_id
    string    用户ID。
  result.issue.assigned_cc_user.[N].user_num_id
    integer    用户短ID。
  result.issue.assigned_cc_user.[N].user_name
    string    用户名称。
  result.issue.assigned_cc_user.[N].domain_id
    string    用户所属域ID。
  result.issue.assigned_cc_user.[N].domain_name
    string    租户名称。
  result.issue.assigned_cc_user.[N].nick_name
    string    用户昵称。
  result.issue.assigned_cc_user.[N].role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  result.issue.assigned_cc_user.[N].role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  result.issue.assigned_cc_user.[N].role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  result.issue.assigned_to.user_id
    string    用户ID。
  result.issue.assigned_to.user_num_id
    integer    用户短ID。
  result.issue.assigned_to.user_name
    string    用户名称。
  result.issue.assigned_to.domain_id
    string    用户所属域ID。
  result.issue.assigned_to.domain_name
    string    租户名称。
  result.issue.assigned_to.nick_name
    string    用户昵称。
  result.issue.assigned_to.role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  result.issue.assigned_to.role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  result.issue.assigned_to.role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  result.issue.start_date
    string    **参数解释：**
    工作项的预计开始时间，时间戳格式（示例：1754323200000）。
    **取值范围：**
    不涉及。
  result.issue.created_on
    string    **参数解释：**
    工作项创建时间，时间戳格式（示例：1754374102000）。
    **取值范围：**
    不涉及。
  result.issue.author.user_id
    string    用户ID。
  result.issue.author.user_num_id
    integer    用户短ID。
  result.issue.author.user_name
    string    用户名称。
  result.issue.author.domain_id
    string    用户所属域ID。
  result.issue.author.domain_name
    string    租户名称。
  result.issue.author.nick_name
    string    用户昵称。
  result.issue.author.role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  result.issue.author.role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  result.issue.author.role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  result.issue.custom_fields.[N].name
    string    **参数解释：**
    自定义字段。
    **取值范围：**
    不涉及。
  result.issue.custom_fields.[N].value
    string    **参数解释：**
    自定义字段对应的值。
    **取值范围：**
    不涉及。
  result.issue.custom_fields.[N].new_name
    string    **参数解释：**
    自定义字段修改后的名称。
    **取值范围：**
    不涉及。
  result.issue.custom_value_new.custom_field
    string    **参数解释：**
    自定义字段。
    **取值范围：**
    不涉及。
  result.issue.custom_value_new.field_name
    string    **参数解释：**
    自定义字段名称。
    **取值范围：**
    不涉及。
  result.issue.custom_value_new.value
    string    **参数解释：**
    自定义属性对应的值，多个值以英文逗号区分开。
    **取值范围：**
    不涉及。
  result.issue.custom_value_new.field_type
    string    **参数解释：**
    自定义字段类型。
    **取值范围：**
    textArea 多行文本
    text 单行文本
    select 下拉框
    number 数字
    time_date 日期
    checkbox 多选框
    radio 单选框。
  result.issue.custom_value_new.description
    string    **参数解释：**
    自定义字段描述。
    **取值范围：**
    不涉及。
  result.issue.developer.user_id
    string    用户ID。
  result.issue.developer.user_num_id
    integer    用户短ID。
  result.issue.developer.user_name
    string    用户名称。
  result.issue.developer.domain_id
    string    用户所属域ID。
  result.issue.developer.domain_name
    string    租户名称。
  result.issue.developer.nick_name
    string    用户昵称。
  result.issue.developer.role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  result.issue.developer.role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  result.issue.developer.role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  result.issue.domain.id
    integer    **参数解释：**
    领域id。
    **取值范围：**
    不涉及。
  result.issue.domain.name
    string    **参数解释：**
    领域名称。
    **取值范围：**
    不涉及。
  result.issue.done_ratio
    integer    **参数解释：**
    工作项完成度。
    **取值范围：**
    不涉及。
  result.issue.end_time
    string    **参数解释：**
    工作项的预计结束时间，时间戳格式（示例：1754323200000）。
    **取值范围：**
    不涉及。
  result.issue.expected_work_hours
    number    **参数解释：**
    工作项的预计完成工时（单位：人/时）。
    **取值范围：**
    不涉及。
  result.issue.id
    integer    **参数解释：**
    工作项id。
    **取值范围：**
    不涉及。
  result.issue.project.identifier
    string    **参数解释：**
    项目uuid
    **取值范围：**
    不涉及。
  result.issue.project.name
    string    **参数解释：**
    项目名称
    **取值范围：**
    不涉及。
  result.issue.project.id
    integer    **参数解释：**
    项目数字id
    **取值范围：**
    不涉及。
  result.issue.project.project_type
    string    **参数解释：**
    项目类型
    **取值范围：**
    scrum。
  result.issue.iteration.id
    integer    **参数解释：**
    工作项的迭代id。
    **取值范围：**
    不涉及。
  result.issue.iteration.name
    string    **参数解释：**
    工作项的迭代名称。
    **取值范围：**
    不涉及。
  result.issue.story_point.id
    integer    **参数解释：**
    工作项的故事点id。
    **取值范围：**
    不涉及。
  result.issue.story_point.name
    string    **参数解释：**
    工作项的故事点名称。
    **取值范围：**
    不涉及。
  result.issue.module.id
    integer    **参数解释：**
    工作项的模块id。
    **取值范围：**
    不涉及。
  result.issue.module.name
    string    **参数解释：**
    工作项的模块名称。
    **取值范围：**
    不涉及。
  result.issue.subject
    string    **参数解释：**
    工作项的标题。
    **取值范围：**
    不涉及。
  result.issue.parent_issue.id
    integer    **参数解释：**
    工作项的父工作项id。
    **取值范围：**
    不涉及。
  result.issue.parent_issue.name
    string    **参数解释：**
    工作项的父工作项名称。
    **取值范围：**
    不涉及。
  result.issue.priority.id
    integer    **参数解释：**
    工作项的优先级id。
    **取值范围：**
    不涉及。
  result.issue.priority.name
    string    **参数解释：**
    工作项的优先级名称。
    **取值范围：**
    高，中，低。
  result.issue.severity.id
    integer    **参数解释：**
    工作项的重要程度id。
    **取值范围：**
    不涉及。
  result.issue.severity.name
    string    **参数解释：**
    工作项的重要程度名称。
    **取值范围：**
    不涉及。
  result.issue.status.id
    integer    **参数解释：**
    工作项的当前状态id。
    **取值范围：**
    不涉及。
  result.issue.status.name
    string    **参数解释：**
    工作项的当前状态名称。
    **取值范围：**
    不涉及。
  result.issue.release_dev
    string    **参数解释：**
    工作项发布版本号。
    **取值范围：**
    不涉及。
  result.issue.find_release_dev
    string    **参数解释：**
    缺陷发现版本号（仅Bug类型工作项具备该字段）。
    **取值范围：**
    不涉及。
  result.issue.env.id
    integer    **参数解释：**
    缺陷发现环境id。
    **取值范围：**
    不涉及。
  result.issue.env.name
    string    **参数解释：**
    缺陷发现环境名称。
    **取值范围：**
    不涉及。
  result.issue.tracker.id
    integer    **参数解释：**
    工作项的类型id。
    **取值范围：**
    2，3，5，6，7。
  result.issue.tracker.name
    string    **参数解释：**
    工作项的类型名称。
    **取值范围：**
    2：任务/Task
    3：缺陷/Bug
    5：Epic
    6：Feature
    7：Story。
  result.issue.updated_on
    string    **参数解释：**
    工作项的最后更新时间，时间戳格式（示例：1754374102000）。
    **取值范围：**
    不涉及。
  result.issue.closed_time
    string    **参数解释：**
    工作项的关闭时间，时间戳格式（示例：1754374102000）。
    **取值范围：**
    不涉及。
  result.issue.description
    string    **参数解释：**
    工作项描述。
    **取值范围：**
    不涉及。
  result.issue.accessories_list.[N].attachment_id
    integer    **参数解释：**
    附件id。
    **取值范围：**
    不涉及。
  result.issue.accessories_list.[N].issue_id
    integer    **参数解释：**
    工作项数字id。
    **取值范围：**
    不涉及。
  result.issue.accessories_list.[N].creator_num_id
    integer    **参数解释：**
    附件的上传者数字ID。
    **取值范围：**
    不涉及。
  result.issue.accessories_list.[N].created_date
    string    **参数解释：**
    附件创建时间（示例：2025-08-04 19:43:46）。
    **取值范围：**
    不涉及。
  result.issue.accessories_list.[N].file_name
    string    **参数解释：**
    附件名称。
    **取值范围：**
    不涉及。
  result.issue.accessories_list.[N].container_type
    string    **参数解释：**
    附件所属类型。
    **取值范围：**
    scrum。
  result.issue.accessories_list.[N].disk_file_name
    string    **参数解释：**
    附件在服务器上实际名称。
    **取值范围：**
    不涉及。
  result.issue.accessories_list.[N].digest
    string    **参数解释：**
    附件来源。
    **取值范围：**
    1：工作项本地上传的文档；2：关联的文档。
  result.issue.accessories_list.[N].disk_directory
    string    **参数解释：**
    附件在服务器上的路径。
    **取值范围：**
    不涉及。
  result.issue.accessories_list.[N].creator_id
    string    **参数解释：**
    附件的上传者uuid。
    **取值范围：**
    不涉及。
  result.issue.inner_text
    string    **参数解释：**
    工作项更新的评论内容。
    **取值范围：**
    不涉及。
  status
    string    **参数解释：**
    返回状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "issue": {
      "actual_work_hours": 0,
      "assigned_cc_user": [],
      "assigned_to": {
        "assigned_nick_name": "xxxxxx",
        "first_name": "xxxxxx",
        "id": 1111,
        "identifier": "xxxxxx",
        "last_name": "xxxxxx",
        "name": "xxxxxx"
      },
      "author": {
        "assigned_nick_name": "xxxxxx",
        "first_name": "xxxxxx",
        "id": 1111,
        "identifier": "xxxxxx",
        "last_name": "xxxxxx",
        "name": "xxxxxx"
      },
      "created_on": "1754463933000",
      "description": "\u003cp\u003e\u003cstrong\u003eTEST\u003c/strong\u003e\u003c/p\u003e",
      "developer": {},
      "done_ratio": 0,
      "expected_work_hours": 0,
      "id": 2884419,
      "inner_text": "TEST1",
      "module": {},
      "priority": {
        "id": 2,
        "name": "中"
      },
      "project": {
        "id": 6345282,
        "identifier": "310eed4d6160446cb294a8bacfd46e7e",
        "name": "APIFunction202507Cukr9K"
      },
      "release_dev": "",
      "severity": {
        "id": 12,
        "name": "一般"
      },
      "status": {
        "id": 1,
        "name": "新建"
      },
      "story_point": {
        "id": 3,
        "name": "1"
      },
      "subject": "TEST",
      "tracker": {
        "id": 7,
        "name": "Story"
      },
      "updated_on": "1754463933000"
    }
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
