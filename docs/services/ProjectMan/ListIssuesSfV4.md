# ListIssuesSfV4

工作项类型id, 分页参数，创建时间查询项目的工作项

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/issues`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --created_time_interval
    optional    string    query    创建工作项的时间(查询的起始时间,查询的结束时间)
  --limit
    optional    integer    query    每页数量 最小1,最大100
  --offset
    optional    integer    query    偏移量 从0开始
  --tracker_id
    optional    integer    query    工作项类型
  --updated_time_interval
    optional    string    query    更新工作项的时间(查询的起始时间,查询的结束时间)
```

## 请求示例

1. 执行 `hcloud ProjectMan ListIssuesSfV4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListIssuesSfV4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "created_time_interval": "value",
    "limit": 1,
    "offset": 1,
    "tracker_id": 1,
    "updated_time_interval": "value"
  }
}
```

```bash
hcloud ProjectMan ListIssuesSfV4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  issues.[N].actual_work_hours
    number    实际工时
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
  issues.[N].author.user_id
    string    用户uuid
  issues.[N].author.user_num_id
    integer    用户数字id
  issues.[N].author.id
    integer    用户id
  issues.[N].author.name
    string    用户名
  issues.[N].author.nick_name
    string    昵称
  issues.[N].begin_time
    integer    工作项开始时间
  issues.[N].closed_time
    integer    关闭工作项的时间
  issues.[N].created_time
    integer    创建时间
  issues.[N].custom_feilds.[N].key
    string    自定义工作项属性
  issues.[N].custom_feilds.[N].name
    string    自定义工作项名称
  issues.[N].custom_feilds.[N].value
    string    自定义工作项值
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
  issues.[N].discover_version
    string    发现问题的版本
  issues.[N].end_time
    integer    工作项结束时间
  issues.[N].done_ratio
    integer    工作项进度值
  issues.[N].expected_work_hours
    number    预计工时
  issues.[N].order
    integer    顺序
  issues.[N].parent_issue_id
    integer    父工作项的id
  issues.[N].release_version
    string    发布的版本
  issues.[N].root_issue_id
    integer    根工作项的id
  issues.[N].story_point.id
    integer    故事点id
  issues.[N].story_point.name
    string    故事点
  issues.[N].domain.id
    integer    领域id
  issues.[N].domain.name
    string    领域
  issues.[N].iteration.id
    integer    迭代id
  issues.[N].iteration.name
    string    迭代名
  issues.[N].module.id
    integer    模块id
  issues.[N].module.name
    string    模块
  issues.[N].priority.id
    integer    优先级id
  issues.[N].priority.name
    string    优先级
  issues.[N].severity.id
    integer    重要程度id
  issues.[N].severity.name
    string    重要程度
  issues.[N].status.id
    integer    状态id
  issues.[N].status.name
    string    状态名称
  issues.[N].tracker.id
    integer    类型id
  issues.[N].tracker.name
    string    类型名称
  issues.[N].subject
    string    工作项标题
  issues.[N].updated_time
    integer    工作项更新时间
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"issues\": [\n    {\n      \"actual_work_hours\": 10,\n      \"assigned_user\": {\n        \"id\": 4091,\n        \"name\": \"demo_user_name\",\n        \"nick_name\": \"demo\"\n      },\n      \"author\": {\n        \"id\": 4091,\n        \"name\": \"demo_user_name\",\n        \"nick_name\": \"demo\"\n      },\n      \"begin_time\": 1590940800000,\n      \"closed_time\": 1590940800000,\n      \"created_time\": 1590940800000,\n      \"custom_feilds\": [\n        {\n          \"key\": \"customField15\",\n          \"name\": \"single\",\n          \"value\": \"15Demo\"\n        }\n      ],\n      \"developer\": {\n        \"id\": 4091,\n        \"name\": \"demo_user_name\",\n        \"nick_name\": \"demo\"\n      },\n      \"discover_version\": \"ProjectMan 8.0.0\",\n      \"end_time\": 1590940800000,\n      \"done_ratio\": 0,\n      \"expected_work_hours\": 9,\n      \"order\": 1,\n      \"parent_issue_id\": 123,\n      \"release_version\": \"ProjectMan 8.0.0\",\n      \"root_issue_id\": 0,\n      \"story_point\": {\n        \"id\": 1,\n        \"name\": \"0\"\n      },\n      \"domain\": {\n        \"id\": 14,\n        \"name\": \"性能\"\n      },\n      \"iteration\": {\n        \"id\": 456,\n        \"name\": \"迭代1\"\n      },\n      \"module\": {\n        \"id\": 456,\n        \"name\": \"Project\"\n      },\n      \"priority\": {\n        \"id\": 1,\n        \"name\": \"低\"\n      },\n      \"severity\": {\n        \"id\": 12,\n        \"name\": \"一般\"\n      },\n      \"status\": {\n        \"id\": 1,\n        \"name\": \"新建\"\n      },\n      \"tracker\": {\n        \"id\": 7,\n        \"name\": \"story\"\n      },\n      \"subject\": \"demo\",\n      \"updated_time\": 1576114296000\n    }\n  ],\n  \"total\": 1\n}"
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
