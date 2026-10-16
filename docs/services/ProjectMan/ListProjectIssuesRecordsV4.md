# ListProjectIssuesRecordsV4

查询项目下所有工作项的历史记录

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/issues/records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页数量 最小1,最大100
  --offset
    optional    integer    query    偏移量 从0开始,offset是limit的整数倍，limit=10,offset=0,10,20...
  --operated_time_interval
    optional    string    query    变更工作项的时间(查询的起始时间,查询的结束时间)
```

## 请求示例

```bash
hcloud ProjectMan ListProjectIssuesRecordsV4 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  records.[N].field_key
    string    操作的字段
  records.[N].field_name
    string    操作字段的含义
  records.[N].id
    integer    历史记录id
  records.[N].issue_id
    integer    工作项id
  records.[N].new_value
    string    变更后的值,json字符串
  records.[N].old_value
    string    变更前的值,json字符串
  records.[N].operated_time
    integer    变更的时间
  records.[N].operation
    string    操作类型,新建，修改，删除
  records.[N].operator.user_id
    string    用户uuid
  records.[N].operator.user_num_id
    integer    用户数字id
  records.[N].operator.id
    integer    用户id
  records.[N].operator.name
    string    用户名
  records.[N].operator.nick_name
    string    昵称
  records.[N].property
    string    变更的属性
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"records\": [\n    {\n      \"field_key\": \"status\",\n      \"field_name\": \"状态\",\n      \"id\": 789,\n      \"issue_id\": 123,\n      \"new_value\": \"{\\\"id\\\":\\\"2\\\", \\\"name\\\":\\\"开发中\\\"}\",\n      \"old_value\": \"{\\\"id\\\":\\\"1\\\", \\\"name\\\":\\\"创建\\\"}\",\n      \"operated_time\": 1601175640000,\n      \"operation\": \"修改\",\n      \"operator\": {\n        \"id\": 4091,\n        \"name\": \"demo_user_name\",\n        \"nick_name\": \"张三\"\n      },\n      \"property\": \"attr\"\n    }\n  ],\n  \"total\": 1\n}"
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
