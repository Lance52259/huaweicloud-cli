# BatchListAssociatedIssues

查询当前项目下已经关联的工作项

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/issues/batch-associated-issues`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页数量
  --offset
    optional    integer    query    偏移量
```

## 请求示例

```bash
hcloud ProjectMan BatchListAssociatedIssues --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  issues.[N].source_issue_id
    integer    关联工作项ID
  issues.[N].subject
    string    工作项标题
  issues.[N].issue_id
    integer    工作项ID
  issues.[N].project.project_name
    string    项目名称
  issues.[N].project.project_id
    string    项目id
  issues.[N].user.user_num_id
    integer    用户数字id
  issues.[N].user.user_id
    string    用户uuid
  issues.[N].user.user_name
    string    账号名
  issues.[N].user.nick_name
    string    用户昵称
  issues.[N].status.id
    string    状态id
  issues.[N].status.name
    string    状态id对应的值
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"issues\": [\n    {\n      \"source_issue_id\": 1235,\n      \"subject\": \"demo\",\n      \"issue_id\": 1234,\n      \"project\": {\n        \"project_name\": \"demo\",\n        \"project_id\": \"58d9050550c847c89885c1797a718b0c\"\n      },\n      \"user\": {\n        \"user_num_id\": 4091,\n        \"user_id\": \"a360371833bf4c558f796fd707b44daf\",\n        \"user_name\": \"demo_user_name_xiongzhitest001\",\n        \"nick_name\": \"bear\"\n      },\n      \"status\": {\n        \"id\": \"1\",\n        \"name\": \"未开始\"\n      }\n    }\n  ],\n  \"total\": 12\n}"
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
