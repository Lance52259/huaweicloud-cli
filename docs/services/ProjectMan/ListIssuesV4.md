# ListIssuesV4

根据筛选条件查询工作项

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v4/projects/{{project_id}}/issues`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --assigned_ids.[N]
    optional    array<integer>    body    处理人id
  --closed_time_interval
    optional    string    body    根据工作项的结束时间查询工作项，(查询的起始时间,查询的结束时间)
  --created_time_interval
    optional    string    body    根据工作项的创建时间查询工作项，(查询的起始时间,查询的结束时间)
  --creator_ids.[N]
    optional    array<integer>    body    创建者id
  --custom_fields.[N].custom_field
    optional    string    body    自定义属性字段
  --custom_fields.[N].value
    optional    string    body    自定义属性对应的值
  --developer_ids.[N]
    optional    array<integer>    body    开发人id,对应用户信息的数字id
  --domain_ids.[N]
    optional    array<integer>    body    id, 领域,
    14 '性能',
    15 '功能',
    16 '可靠性',
    17 '网络安全',
    18 '可维护性',
    19 '其他DFX',
    20 '可用性',
  --done_ratios.[N]
    optional    array<integer>    body    完成度
  --include_deleted
    optional    boolean    body    true 查询的工作项包含已经逻辑删除的，false 查询的工作项不包含已经删除的
  --iteration_ids.[N]
    optional    array<integer>    body    迭代id
  --limit
    optional    integer    body    每页显示数量
  --module_ids.[N]
    optional    array<integer>    body    模块id
  --offset
    optional    integer    body    分页索引，偏移量，offset是limit的整数倍数，limit=10,offset=0,10,20...
  --priority_ids.[N]
    optional    array<integer>    body    优先级,
      1 低,
      2 中,
      3 高,
  --query_type
    optional    string    body    查询类型 backlog feature epic
  --severity_ids.[N]
    optional    array<integer>    body    重要程度,
      10 关键,
      11 重要,
      12 一般,
      13 提示,
  --status_ids.[N]
    optional    array<integer>    body    状态   id,
    新建   1,
    进行中 2,
    已解决 3,
    测试中 4,
    已关闭 5,
    已拒绝 6,
  --story_point_ids.[N]
    optional    array<integer>    body    故事点id
  --tracker_ids.[N]
    optional    array<integer>    body    工作项类型,2任务/Task,3缺陷/Bug,5Epic,6Feature,7Story
  --updated_time_interval
    optional    string    body    根据工作项的更新时间查询工作项，(查询的起始时间,查询的结束时间)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan ListIssuesV4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListIssuesV4 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "assigned_ids": [
      {}
    ],
    "closed_time_interval": "1576114296000,1576114396000",
    "created_time_interval": "1576114296000,1576114396000",
    "creator_ids": [
      {}
    ],
    "custom_fields": [
      {
        "custom_field": "custom_field21",
        "value": "多选框选项1,多选框选项2"
      }
    ],
    "developer_ids": [
      {}
    ],
    "domain_ids": [
      {}
    ],
    "done_ratios": [
      {}
    ],
    "include_deleted": false,
    "iteration_ids": [
      {}
    ],
    "limit": 10,
    "module_ids": [
      {}
    ],
    "offset": 0,
    "priority_ids": [
      {}
    ],
    "query_type": "backlog",
    "severity_ids": [
      {}
    ],
    "status_ids": [
      {}
    ],
    "story_point_ids": [
      {}
    ],
    "tracker_ids": [
      {}
    ],
    "updated_time_interval": "1576114296000,1576114396000"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan ListIssuesV4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  issues.[N]
    array<string>    工作项列表
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"issues\": [\n    {\n      \"actual_work_hours\": 0,\n      \"assigned_cc_user\": [\n        {\n          \"id\": 4091,\n          \"name\": \"demo_user_name\",\n          \"nick_name\": \"张三\"\n        }\n      ],\n      \"assigned_user\": {\n        \"id\": 4091,\n        \"name\": \"demo_user_name\",\n        \"nick_name\": \"张三\"\n      },\n      \"begin_time\": \"2020-09-12\",\n      \"created_time\": \"2020-09-13 14:40:11\",\n      \"creator\": {\n        \"id\": 4091,\n        \"name\": \"demo_user_name\",\n        \"nick_name\": \"张三\"\n      },\n      \"custom_fields\": [\n        {\n          \"name\": \"customField16\",\n          \"value\": \"多选框\",\n          \"new_name\": \"custom_field16\"\n        }\n      ],\n      \"new_custom_fields\": [\n        {\n          \"custom_field\": \"custom_field16\",\n          \"field_name\": \"field_name\",\n          \"value\": \"多选框1,多选框2\"\n        }\n      ],\n      \"developer\": {\n        \"id\": 4091,\n        \"name\": \"demo_user_name\",\n        \"nick_name\": \"张三\"\n      },\n      \"domain\": {\n        \"id\": 14,\n        \"name\": \"性能\"\n      },\n      \"done_ratio\": 0,\n      \"end_time\": \"2020-09-19\",\n      \"expected_work_hours\": 9,\n      \"id\": 4567,\n      \"project\": {\n        \"project_id\": \"526cefde62004de2b62b5e8dd2c2b3af\",\n        \"project_name\": \"testDemo\",\n        \"project_num_id\": 78953\n      },\n      \"iteration\": {\n        \"id\": 456,\n        \"name\": \"迭代1\"\n      },\n      \"module\": {\n        \"id\": 456,\n        \"name\": \"Project\"\n      },\n      \"name\": \"国际化整改\",\n      \"parent_issue\": {\n        \"id\": 123,\n        \"name\": \"提供查询项目成员的功能\"\n      },\n      \"priority\": {\n        \"id\": 1,\n        \"name\": \"低\"\n      },\n      \"order\": {\n        \"id\": 1,\n        \"name\": \"1\"\n      },\n      \"severity\": {\n        \"id\": 12,\n        \"name\": \"一般\"\n      },\n      \"status\": {\n        \"id\": 1,\n        \"name\": \"新建\"\n      },\n      \"release_dev\": \"0727\",\n      \"find_release_dev\": \"0728\",\n      \"env\": {\n        \"id\": 36,\n        \"name\": \"测试环境\"\n      },\n      \"tracker\": {\n        \"id\": 7,\n        \"name\": \"story\"\n      },\n      \"updated_time\": \"2020-09-14 14:40:11\",\n      \"closed_time\": \"2020-09-15 14:40:11\",\n      \"deleted\": false\n    }\n  ],\n  \"total\": 1\n}"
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
