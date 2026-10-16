# ListIssueRecordsV4

获取工作项历史记录

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/issue/{{issue_id}}/records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    integer    path    工作项id
  --limit
    optional    integer    query    每页显示的数量,每页最多显示100条
  --offset
    optional    integer    query    分页索引，偏移量,offset是limit的整数倍，limit=10,offset=0,10,20...
```

## 请求示例

```bash
hcloud ProjectMan ListIssueRecordsV4 --cli-profile=profileName --project_id=value --issue_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    操作记录id (已废弃)
  created_time
    integer    创建时间 (已废弃)
  records.[N].id
    integer    操作记录id
  records.[N].created_time
    integer    操作记录创建时间
  records.[N].user.user_num_id
    integer    用户数字id
  records.[N].user.user_name
    string    登录名
  records.[N].user.nick_name
    string    昵称
  records.[N].user.user_id
    string    用户32位的uuid
  records.[N].details.[N].property
    string    操作属性
  records.[N].details.[N].old_value
    string    上次的记录
  records.[N].details.[N].new_value
    string    当前值
  records.[N].details.[N].operation
    string    操作
  records.[N].details.[N].id
    integer    操作记录的id
  records.[N].details.[N].name
    string    操作的字段
  total
    integer    操作记录总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"id\": 1221,\n  \"created_time\": \"1597116605000\",\n  \"records\": [\n    {\n      \"id\": 1234,\n      \"created_time\": 1617764919000,\n      \"user\": {\n        \"user_num_id\": 4091,\n        \"user_name\": \"demo_user_name\",\n        \"nick_name\": \"aaa\",\n        \"user_id\": \"a360371833bf4c558f796fd707b44daf\"\n      },\n      \"details\": [\n        {\n          \"property\": 1,\n          \"old_value\": 1,\n          \"new_value\": 2,\n          \"operation\": \"批量编辑\",\n          \"id\": 3597,\n          \"name\": \"标题\"\n        }\n      ]\n    }\n  ],\n  \"total\": 1\n}"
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
