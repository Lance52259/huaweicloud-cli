# ListWorkitems

查询看板项目下的工作项

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/work-items`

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
```

## 请求示例

```bash
hcloud ProjectMan ListWorkitems --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  work_items.[N].id
    string    工作项id
  work_items.[N].description
    string    工作项描述
  work_items.[N].actual_work_hours
    number    实际工时
  work_items.[N].assigned_user.id
    string    用户32位uuid
  work_items.[N].assigned_user.name
    string    用户名
  work_items.[N].assigned_user.nick_name
    string    昵称
  work_items.[N].author.id
    string    用户32位uuid
  work_items.[N].author.name
    string    用户名
  work_items.[N].author.nick_name
    string    昵称
  work_items.[N].begin_time
    string    工作项开始时间
  work_items.[N].created_time
    string    创建时间
  work_items.[N].tags.[N].id
    string    标签id
  work_items.[N].tags.[N].name
    string    标签名
  work_items.[N].developer.id
    string    用户32位uuid
  work_items.[N].developer.name
    string    用户名
  work_items.[N].developer.nick_name
    string    昵称
  work_items.[N].assigned_cc_user.[N].id
    string    用户32位uuid
  work_items.[N].assigned_cc_user.[N].name
    string    用户名
  work_items.[N].assigned_cc_user.[N].nick_name
    string    昵称
  work_items.[N].discover_version
    string    发现问题的版本
  work_items.[N].end_time
    string    工作项结束时间
  work_items.[N].done_ratio
    string    工作项进度值
  work_items.[N].expected_work_hours
    number    预计工时
  work_items.[N].order
    string    顺序
  work_items.[N].parent_work_item_id
    string    父工作项的id
  work_items.[N].release_version
    string    发布的版本
  work_items.[N].story_point
    string    故事点
  work_items.[N].domain.id
    string    领域id
  work_items.[N].domain.name
    string    领域
  work_items.[N].iteration.id
    string    迭代id
  work_items.[N].iteration.name
    string    迭代名
  work_items.[N].module.id
    string    模块id
  work_items.[N].module.name
    string    模块
  work_items.[N].priority
    string    工作项优先级
  work_items.[N].severity
    string    严重的程度
    "提示",
    "一般",
    "严重",
    "致命"
  work_items.[N].status.id
    string    状态id
  work_items.[N].status.name
    string    状态名称
  work_items.[N].subject
    string    工作项标题
  work_items.[N].updated_time
    string    更新时间
  work_items.[N].sequence
    string    工作项编号
  work_items.[N].important
    string    重要程度
    "关键",
    "重要",
    "一般",
    "提示"
  work_items.[N].custom_fields.[N].field_id
    string    自定义字段id
  work_items.[N].custom_fields.[N].field_name
    string    自定义字段名称
  work_items.[N].custom_fields.[N].field_type
    string    自定义字段类型, "Date","Number","DateTime", "MultiLineText","SingleLineText", "Select",  "Checkbox"
  work_items.[N].custom_fields.[N].field_option_source
    string    自定义字段的选项源,CUSTOM，USER，DOMAIN，ITERATION，MODULE，TAG
  work_items.[N].custom_fields.[N].value
    string    自定义字段值,
    (field_type为Date,Number,DateTime时,field_option_source为空，value值是数字的字符串)，
    (field_type为MultiLineText,SingleLineText时,field_option_source为空，value值是文本字符串)，
    (field_type为Select ,field_option_source为CUSTOM时，value值是文本字符串)
    (field_type为Select ,field_option_source为USER，DOMAIN，ITERATION，MODULE，TAG时，value值是Json格式{}),
    (field_type为Checkbox ,field_option_source为CUSTOM时，value值是字符串数组[\"aaa\"]),
    (field_type为"Checkbox" ,field_option_source为USER，DOMAIN，ITERATION，MODULE，TAG时，value值是Json的数组[{},{}])
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"work_items\": [\n    {\n      \"id\": \"4633454879781163008\",\n      \"description\": \"demo\",\n      \"actual_work_hours\": 10,\n      \"assigned_user\": {\n        \"id\": \"665b542eb4c14b53a15ead449f28b0ba\",\n        \"name\": \"demo_user_name\",\n        \"nick_name\": \"demo\"\n      },\n      \"author\": {\n        \"id\": \"665b542eb4c14b53a15ead449f28b0ba\",\n        \"name\": \"demo_user_name\",\n        \"nick_name\": \"demo\"\n      },\n      \"begin_time\": \"1590940800000\",\n      \"created_time\": \"1590940800000\",\n      \"tags\": [\n        {\n          \"id\": \"456\",\n          \"name\": \"tagdemo\"\n        }\n      ],\n      \"developer\": {\n        \"id\": \"665b542eb4c14b53a15ead449f28b0ba\",\n        \"name\": \"demo_user_name\",\n        \"nick_name\": \"demo\"\n      },\n      \"assigned_cc_user\": [\n        {\n          \"id\": \"665b542eb4c14b53a15ead449f28b0ba\",\n          \"name\": \"demo_user_name\",\n          \"nick_name\": \"demo\"\n        }\n      ],\n      \"discover_version\": \"ProjectMan 8.0.0\",\n      \"end_time\": \"1590940800000\",\n      \"done_ratio\": \"10%\",\n      \"expected_work_hours\": 9,\n      \"order\": \"1\",\n      \"parent_work_item_id\": \"4633454879781163001\",\n      \"release_version\": \"ProjectMan 8.0.0\",\n      \"story_point\": \"0\",\n      \"domain\": {\n        \"id\": \"14\",\n        \"name\": \"性能\"\n      },\n      \"iteration\": {\n        \"id\": \"456\",\n        \"name\": \"迭代1\"\n      },\n      \"module\": {\n        \"id\": \"456\",\n        \"name\": \"Project\"\n      },\n      \"priority\": \"低\",\n      \"severity\": \"一般\",\n      \"status\": {\n        \"id\": \"d25fe91f7f6b489db5f804e66ac3b360\",\n        \"name\": \"新建\"\n      },\n      \"subject\": \"demosubject\",\n      \"updated_time\": \"1595832054113\",\n      \"sequence\": \"5500756\",\n      \"important\": \"提示\",\n      \"custom_fields\": [\n        {\n          \"field_id\": \"d25fe91f7f6b489db5f804e66a0\",\n          \"field_name\": \"customField\",\n          \"field_type\": \"Select\",\n          \"field_option_source\": \"USER\",\n          \"value\": \"{\\\"id\\\":\\\"d25fe91f7f6b489db5f804e66a0\\\",\\\"name\\\":\\\"devcloud_test001\\\",\\\"nick_name\\\":\\\"demo\\\"}\"\n        }\n      ]\n    }\n  ],\n  \"total\": 1\n}"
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
