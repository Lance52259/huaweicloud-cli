# CreateSystemIssueV4

拥有IAM细粒度权限（projectmanConfig:systemSettingField:set）且在devcloud项目中有创建工作项的权限的用户可以设置工作项的创建者

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/projects/{{project_id}}/system/issue`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --creator.user_id
    required    string    body    指定工作项的创建者用户id
  --name
    required    string    body    标题
  --priority_id
    required    integer    body    优先级,
      1 低,
      2 中,
      3 高,
  --tracker_id
    required    integer    body    工作项类型, 2任务/Task,3缺陷/Bug,5Epic,6Feature,7Story;
        5 只能为 6 的父工作项类型;
        6 只能为 7 的父工作项类型;
        7 只能为 2,3的父;
  --actual_work_hours
    optional    number    body    实际工时
  --assigned_id
    optional    integer    body    处理人id,对应用户信息的数字id
  --begin_time
    optional    string    body    开始时间，年-月-日
  --custom_fields.[N].name
    optional    string    body    自定义字段
  --custom_fields.[N].value
    optional    string    body    自定义字段值
  --description
    optional    string    body    描述信息
  --developer_id
    optional    integer    body    开发者id,对应用户信息的数字id
  --domain_id
    optional    integer    body    id 领域,
    14 '性能',
    15 '功能',
    16 '可靠性'
    17 '网络安全'
    18 '可维护性'
    19 '其他DFX'
    20 '可用性'
  --done_ratio
    optional    integer    body    工作项进度值
  --end_time
    optional    string    body    结束时间，年-月-日
  --expected_work_hours
    optional    number    body    预计工时
  --iteration_id
    optional    integer    body    迭代id
  --module_id
    optional    integer    body    模块id
  --new_custom_fields.[N].custom_field
    optional    string    body    自定义字段
  --new_custom_fields.[N].custom_field
    optional    string    body    自定义字段
  --new_custom_fields.[N].field_name
    optional    string    body    自定义字段名称
  --new_custom_fields.[N].field_name
    optional    string    body    自定义字段名称
  --new_custom_fields.[N].value
    optional    string    body    自定义属性对应的值，多个值以英文逗号区分开
  --new_custom_fields.[N].value
    optional    string    body    自定义属性对应的值，多个值以英文逗号区分开
  --parent_issue_id
    optional    integer    body    父工作项的id,创建子工作项时必填，父工作项的类型tracker_id不能为2,3
  --severity_id
    optional    integer    body    重要程度,
      10 关键,
      11 重要,
      12 一般,
      13 提示,
  --status_id
    optional    integer    body    状态   id,
    新建   1,
    进行中 2,
    已解决 3,
    测试中 4,
    已关闭 5,
    已拒绝 6,
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan CreateSystemIssueV4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan CreateSystemIssueV4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "actual_work_hours": 8,
    "assigned_id": 4091,
    "begin_time": "2020-09-12",
    "creator": {
      "user_id": "a360371833bf4c558f796fd707b44daf"
    },
    "custom_fields": [
      {
        "name": "custom_field16",
        "value": "1,2"
      }
    ],
    "description": "将中文对应英文",
    "developer_id": 4091,
    "domain_id": 14,
    "done_ratio": 0,
    "end_time": "2020-09-19",
    "expected_work_hours": 8,
    "iteration_id": 32145,
    "module_id": 123,
    "name": "国际化整改",
    "new_custom_fields": [
      {
        "custom_field": "custom_field16",
        "field_name": "field_name",
        "value": "多选框1,多选框2"
      }
    ],
    "parent_issue_id": 4568,
    "priority_id": 1,
    "severity_id": 12,
    "status_id": 1,
    "tracker_id": 7
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan CreateSystemIssueV4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  actual_work_hours
    number    实际工时
  assigned_cc_user.[N].user_id
    string    用户uuid
  assigned_cc_user.[N].user_num_id
    integer    用户数字id
  assigned_cc_user.[N].id
    integer    用户id
  assigned_cc_user.[N].name
    string    用户名
  assigned_cc_user.[N].nick_name
    string    昵称
  assigned_user.user_id
    string    用户uuid
  assigned_user.user_num_id
    integer    用户数字id
  assigned_user.id
    integer    用户id
  assigned_user.name
    string    用户名
  assigned_user.nick_name
    string    昵称
  begin_time
    string    开始时间，年-月-日
  creator.user_id
    string    用户uuid
  creator.user_num_id
    integer    用户数字id
  creator.id
    integer    用户id
  creator.name
    string    用户名
  creator.nick_name
    string    昵称
  custom_fields.[N].name
    string    自定义属性名
  custom_fields.[N].value
    string    自定义属性对应的值
  custom_fields.[N].new_name
    string    自定义属性名
  new_custom_fields.[N].custom_field
    string    自定义字段
  new_custom_fields.[N].field_name
    string    自定义字段名称
  new_custom_fields.[N].value
    string    自定义属性对应的值，多个值以英文逗号区分开
  developer.user_id
    string    用户uuid
  developer.user_num_id
    integer    用户数字id
  developer.id
    integer    用户id
  developer.name
    string    用户名
  developer.nick_name
    string    昵称
  domain.id
    integer    领域id
  domain.name
    string    领域
  done_ratio
    integer    工作项进度值
  end_time
    string    结束时间，年-月-日
  expected_work_hours
    number    预计工时
  id
    integer    工作项项id
  project.project_id
    string    项目id
  project.project_name
    string    项目名称
  project.project_num_id
    integer    项目数字id
  iteration.id
    integer    迭代id
  iteration.name
    string    迭代名
  module.id
    integer    模块id
  module.name
    string    模块
  parent_issue.id
    integer    父工作项id
  parent_issue.name
    string    父工作项
  priority.id
    integer    优先级id
  priority.name
    string    优先级
  severity.id
    integer    重要程度id
  severity.name
    string    重要程度
  status.id
    integer    状态id
  status.name
    string    状态名称
  tracker.id
    integer    类型id
  tracker.name
    string    类型名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"actual_work_hours\": 0,\n  \"assigned_cc_user\": [\n    {\n      \"id\": 4091,\n      \"name\": \"demo_user_name\",\n      \"nick_name\": \"bear\"\n    }\n  ],\n  \"assigned_user\": {\n    \"id\": 4091,\n    \"name\": \"demo_user_name\",\n    \"nick_name\": \"bear\"\n  },\n  \"begin_time\": \"2020-09-12\",\n  \"creator\": {\n    \"id\": 4091,\n    \"name\": \"demo_user_name\",\n    \"nick_name\": \"bear\"\n  },\n  \"custom_fields\": [\n    {\n      \"name\": \"customField16\",\n      \"value\": \"多选框\",\n      \"new_name\": \"custom_field16\"\n    }\n  ],\n  \"new_custom_fields\": [\n    {\n      \"custom_field\": \"custom_field16\",\n      \"field_name\": \"field_name\",\n      \"value\": \"多选框1,多选框2\"\n    }\n  ],\n  \"developer\": {\n    \"id\": 4091,\n    \"name\": \"demo_user_name\",\n    \"nick_name\": \"bear1\"\n  },\n  \"domain\": {\n    \"id\": 14,\n    \"name\": \"性能\"\n  },\n  \"done_ratio\": 0,\n  \"end_time\": \"2020-09-19\",\n  \"expected_work_hours\": 9,\n  \"id\": 4567,\n  \"project\": {\n    \"project_id\": \"526cefde62004de2b62b5e8dd2c2b3af\",\n    \"project_name\": \"testDemo\",\n    \"project_num_id\": 78953\n  },\n  \"iteration\": {\n    \"id\": 456,\n    \"name\": \"迭代1\"\n  },\n  \"module\": {\n    \"id\": 456,\n    \"name\": \"Project\"\n  },\n  \"parent_issue\": {\n    \"id\": 123,\n    \"name\": \"parentIssue\"\n  },\n  \"priority\": {\n    \"id\": 1,\n    \"name\": \"低\"\n  },\n  \"severity\": {\n    \"id\": 12,\n    \"name\": \"一般\"\n  },\n  \"status\": {\n    \"id\": 1,\n    \"name\": \"新建\"\n  },\n  \"tracker\": {\n    \"id\": 7,\n    \"name\": \"story\"\n  }\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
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
