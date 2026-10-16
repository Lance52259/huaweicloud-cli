# ShowIssueV4

查询工作项详情

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/issues/{{issue_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    integer    path    工作项id
```

## 请求示例

```bash
hcloud ProjectMan ShowIssueV4 --cli-profile=profileName --project_id=value --issue_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
    string    预计开始时间，年-月-日
  created_time
    string    创建时间 年-月-日 时:分:秒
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
  new_custom_fields.[N]
    array<string>    自定义属性值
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
    string    预计结束时间，年-月-日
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
  story_point.id
    integer    故事点id
  story_point.name
    string    故事点名称
  module.id
    integer    模块id
  module.name
    string    模块
  name
    string    标题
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
  release_dev
    string    工作项发布版本号
  find_release_dev
    string    缺陷发现版本号（仅Bug类型工作项具备该字段）
  env.id
    integer    缺陷发现环境id
  env.name
    string    缺陷发现环境名称
  tracker.id
    integer    类型id
  tracker.name
    string    类型名称
  updated_time
    string    更新时间 年-月-日 时:分:秒
  closed_time
    string    关闭时间 年-月-日 时:分:秒
  description
    string    工作项描述
  order.id
    integer    顺序id
  order.name
    string    顺序值
  accessories.[N].attachment_id
    integer    附件id
  accessories.[N].issue_id
    integer    工作鞋ID
  accessories.[N].creator_num_id
    integer    创建者数字ID
  accessories.[N].created_date
    string    附件创建时间
  accessories.[N].file_name
    string    上传时文件名
  accessories.[N].container_type
    string    附件id
  accessories.[N].disk_file_name
    string    附件名称
  accessories.[N].digest
    string    附件id
  accessories.[N].disk_directory
    string    附件路径
  accessories.[N].creator_id
    string    创建这用户uuid
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"actual_work_hours\": 0,\n  \"assigned_cc_user\": [\n    {\n      \"id\": 4091,\n      \"name\": \"demo_user_name\",\n      \"nick_name\": \"bear1\"\n    }\n  ],\n  \"assigned_user\": {\n    \"id\": 4091,\n    \"name\": \"demo_user_name\",\n    \"nick_name\": \"bear1\"\n  },\n  \"begin_time\": \"2020-09-12\",\n  \"created_time\": \"2020-09-13 14:40:11\",\n  \"creator\": {\n    \"id\": 4091,\n    \"name\": \"demo_user_name\",\n    \"nick_name\": \"bear1\"\n  },\n  \"custom_fields\": [\n    {\n      \"name\": \"customField16\",\n      \"value\": \"value\",\n      \"new_name\": \"custom_field16\"\n    }\n  ],\n  \"new_custom_fields\": [\n    {\n      \"custom_field\": \"custom_field16\",\n      \"field_name\": \"bear1\",\n      \"value\": \"bear11,bear12\",\n      \"field_type\": \"textArea\",\n      \"description\": \"description\"\n    }\n  ],\n  \"developer\": {\n    \"id\": 4091,\n    \"name\": \"demo_user_name\",\n    \"nick_name\": \"bear1\"\n  },\n  \"domain\": {\n    \"id\": 14,\n    \"name\": \"性能\"\n  },\n  \"done_ratio\": 0,\n  \"end_time\": \"2020-09-19\",\n  \"expected_work_hours\": 9,\n  \"id\": 4567,\n  \"project\": {\n    \"project_id\": \"526cefde62004de2b62b5e8dd2c2b3af\",\n    \"project_name\": \"testDemo\",\n    \"project_num_id\": 78953\n  },\n  \"iteration\": {\n    \"id\": 456,\n    \"name\": \"iteeration1\"\n  },\n  \"story_point\": {\n     \"id\": 3,\n     \"name\": \"1\"\n  },\n  \"module\": {\n    \"id\": 456,\n    \"name\": \"Project\"\n  },\n  \"name\": \"issueDemo\",\n  \"parent_issue\": {\n    \"id\": 123,\n    \"name\": \"parentDemo\"\n  },\n  \"priority\": {\n    \"id\": 1,\n    \"name\": \"低\"\n  },\n  \"severity\": {\n    \"id\": 12,\n    \"name\": \"一般\"\n  },\n  \"status\": {\n    \"id\": 1,\n    \"name\": \"新建\"\n  },\n  \"release_dev\": \"0727\",\n  \"find_release_dev\": \"0728\",\n  \"env\": {\n    \"id\": 36,\n    \"name\": \"测试环境\"\n  },\n  \"tracker\": {\n    \"id\": 7,\n    \"name\": \"story\"\n  },\n  \"updated_time\": \"2020-09-14 14:40:11\",\n  \"closed_time\": \"2020-09-15 14:40:11\",\n  \"description\": \"demo\",\n  \"order\": {\n    \"id\": 1,\n    \"name\": \"1\"\n  },\n  \"accessories\": [\n    {\n      \"attachment_id\": 123444,\n      \"issue_id\": 123444,\n      \"creator_num_id\": 123444,\n      \"created_date\": \"2021-12-15 15:57:16\",\n      \"file_name\": \"res.jpg\",\n      \"container_type\": \"issue\",\n      \"disk_file_name\": \"f0ef7216-fd05-40d4-8dea-6e6057739bb7.jpg\",\n      \"digest\": 123444,\n      \"disk_directory\": 123444,\n      \"creator_id\": \"a360371833bf4c558f796fd707b44daf\"\n    }\n  ]\n}"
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
