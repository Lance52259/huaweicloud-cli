# ListChildIssuesV4

获取子工作项

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/issues/{{issue_id}}/child`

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
hcloud ProjectMan ListChildIssuesV4 --cli-profile=profileName --project_id=value --issue_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  issues.[N].actual_work_hours
    number    实际工时
  issues.[N].assigned_cc_user.[N].user_id
    string    用户uuid
  issues.[N].assigned_cc_user.[N].user_num_id
    integer    用户数字id
  issues.[N].assigned_cc_user.[N].id
    integer    用户id
  issues.[N].assigned_cc_user.[N].name
    string    用户名
  issues.[N].assigned_cc_user.[N].nick_name
    string    昵称
  issues.[N].assigned_user.user_id
    string    用户uuid
  issues.[N].assigned_user.user_num_id
    integer    用户数字id
  issues.[N].assigned_user.id
    integer    用户id
  issues.[N].assigned_user.name
    string    用户名
  issues.[N].assigned_user.nick_name
    string    昵称
  issues.[N].begin_time
    string    预计开始时间，年-月-日
  issues.[N].created_time
    string    创建时间 年-月-日 时:分:秒
  issues.[N].creator.user_id
    string    用户uuid
  issues.[N].creator.user_num_id
    integer    用户数字id
  issues.[N].creator.id
    integer    用户id
  issues.[N].creator.name
    string    用户名
  issues.[N].creator.nick_name
    string    昵称
  issues.[N].custom_fields.[N].name
    string    自定义属性名
  issues.[N].custom_fields.[N].value
    string    自定义属性对应的值
  issues.[N].custom_fields.[N].new_name
    string    自定义属性名
  issues.[N].new_custom_fields.[N].custom_field
    string    自定义字段
  issues.[N].new_custom_fields.[N].field_name
    string    自定义字段名称
  issues.[N].new_custom_fields.[N].value
    string    自定义属性对应的值，多个值以英文逗号区分开
  issues.[N].developer.user_id
    string    用户uuid
  issues.[N].developer.user_num_id
    integer    用户数字id
  issues.[N].developer.id
    integer    用户id
  issues.[N].developer.name
    string    用户名
  issues.[N].developer.nick_name
    string    昵称
  issues.[N].domain.id
    integer    领域id
  issues.[N].domain.name
    string    领域
  issues.[N].done_ratio
    integer    工作项进度值
  issues.[N].end_time
    string    预计结束时间，年-月-日
  issues.[N].expected_work_hours
    number    预计工时
  issues.[N].id
    integer    工作项项id
  issues.[N].project.project_id
    string    项目id
  issues.[N].project.project_name
    string    项目名称
  issues.[N].project.project_num_id
    integer    项目数字id
  issues.[N].iteration.id
    integer    迭代id
  issues.[N].iteration.name
    string    迭代名
  issues.[N].module.id
    integer    模块id
  issues.[N].module.name
    string    模块
  issues.[N].name
    string    标题
  issues.[N].parent_issue.id
    integer    父工作项id
  issues.[N].parent_issue.name
    string    父工作项
  issues.[N].priority.id
    integer    优先级id
  issues.[N].priority.name
    string    优先级
  issues.[N].order.id
    integer    优先级顺序id
  issues.[N].order.name
    string    优先级顺序名称
  issues.[N].severity.id
    integer    重要程度id
  issues.[N].severity.name
    string    重要程度
  issues.[N].status.id
    integer    状态id
  issues.[N].status.name
    string    状态名称
  issues.[N].release_dev
    string    工作项发布版本号
  issues.[N].find_release_dev
    string    缺陷发现版本号（仅Bug类型工作项具备该字段）
  issues.[N].env.id
    integer    缺陷发现环境id
  issues.[N].env.name
    string    缺陷发现环境名称
  issues.[N].tracker.id
    integer    类型id
  issues.[N].tracker.name
    string    类型名称
  issues.[N].updated_time
    string    更新时间 年-月-日 时:分:秒
  issues.[N].closed_time
    string    关闭时间 年-月-日 时:分:秒
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"issues\": [\n    {\n      \"actual_work_hours\": 0,\n      \"assigned_cc_user\": [\n        {\n          \"id\": 4091,\n          \"name\": \"demo_user_name\",\n          \"nick_name\": \"张三\"\n        }\n      ],\n      \"assigned_user\": {\n        \"id\": 4091,\n        \"name\": \"demo_user_name\",\n        \"nick_name\": \"张三\"\n      },\n      \"begin_time\": \"2020-09-12\",\n      \"created_time\": \"2020-09-13 14:40:11\",\n      \"creator\": {\n        \"id\": 4091,\n        \"name\": \"demo_user_name\",\n        \"nick_name\": \"张三\"\n      },\n      \"custom_fields\": [\n        {\n          \"name\": \"customField16\",\n          \"value\": \"多选框\",\n          \"new_name\": \"custom_field16\"\n        }\n      ],\n      \"new_custom_fields\": [\n        {\n          \"custom_field\": \"custom_field16\",\n          \"field_name\": \"field_name\",\n          \"value\": \"多选框1,多选框2\"\n        }\n      ],\n      \"developer\": {\n        \"id\": 4091,\n        \"name\": \"demo_user_name\",\n        \"nick_name\": \"张三\"\n      },\n      \"domain\": {\n        \"id\": 14,\n        \"name\": \"性能\"\n      },\n      \"done_ratio\": 0,\n      \"end_time\": \"2020-09-19\",\n      \"expected_work_hours\": 9,\n      \"id\": 4567,\n      \"project\": {\n        \"project_id\": \"526cefde62004de2b62b5e8dd2c2b3af\",\n        \"project_name\": \"testDemo\",\n        \"project_num_id\": 78953\n      },\n      \"iteration\": {\n        \"id\": 456,\n        \"name\": \"迭代1\"\n      },\n      \"module\": {\n        \"id\": 456,\n        \"name\": \"Project\"\n      },\n      \"name\": \"国际化整改\",\n      \"parent_issue\": {\n        \"id\": 123,\n        \"name\": \"提供查询项目成员的功能\"\n      },\n      \"priority\": {\n        \"id\": 1,\n        \"name\": \"低\"\n      },\n      \"severity\": {\n        \"id\": 12,\n        \"name\": \"一般\"\n      },\n      \"status\": {\n        \"id\": 1,\n        \"name\": \"新建\"\n      },\n      \"tracker\": {\n        \"id\": 7,\n        \"name\": \"story\"\n      },\n      \"updated_time\": \"2020-09-14 14:40:11\",\n      \"closed_time\": \"2020-09-15 14:40:11\"\n    }\n  ],\n  \"total\": 1\n}"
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
