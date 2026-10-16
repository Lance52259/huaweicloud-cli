# ListAssociatedTestCases

查询关联用例

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/issues/{{issue_id}}/associate-test-cases`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    integer    path    工作项ID
  --limit
    optional    integer    query    每页数量
  --offset
    optional    integer    query    偏移量
```

## 请求示例

```bash
hcloud ProjectMan ListAssociatedTestCases --cli-profile=profileName --project_id=value --issue_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  test_cases.[N].case_id
    string    用例ID
  test_cases.[N].case_num
    string    用例编号
  test_cases.[N].case_name
    string    用例名称
  test_cases.[N].case_level
    string    用例等级
  test_cases.[N].status.id
    string    状态id
  test_cases.[N].status.name
    string    状态id对应的值
  test_cases.[N].creator.user_num_id
    integer    用户数字id
  test_cases.[N].creator.user_id
    string    用户uuid
  test_cases.[N].creator.user_name
    string    账号名
  test_cases.[N].creator.nick_name
    string    用户昵称
  test_cases.[N].owner.user_num_id
    integer    用户数字id
  test_cases.[N].owner.user_id
    string    用户uuid
  test_cases.[N].owner.user_name
    string    账号名
  test_cases.[N].owner.nick_name
    string    用户昵称
  test_cases.[N].project.project_name
    string    项目名称
  test_cases.[N].project.project_id
    string    项目id
  test_cases.[N].is_base_line
    integer    是否基线
  test_cases.[N].type
    string    用例类型
  test_cases.[N].created_time
    integer    创建时间
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"test_cases\": [\n    {\n      \"case_id\": \"36cfaab019dc49cdb53b07aefe553f5a\",\n      \"case_num\": \"1\",\n      \"case_name\": \"demo\",\n      \"case_level\": \"2\",\n      \"status\": {\n        \"id\": \"1\",\n        \"name\": \"未开始\"\n      },\n      \"creator\": {\n        \"user_num_id\": 4091,\n        \"user_id\": \"a360371833bf4c558f796fd707b44daf\",\n        \"user_name\": \"demo_user_name_xiongzhitest001\",\n        \"nick_name\": \"bear1\"\n      },\n      \"owner\": {\n        \"user_num_id\": 4091,\n        \"user_id\": \"a360371833bf4c558f796fd707b44daf\",\n        \"user_name\": \"demo_user_name_xiongzhitest001\",\n        \"nick_name\": \"bear1\"\n      },\n      \"project\": {\n        \"project_name\": \"demo\",\n        \"project_id\": \"58d9050550c847c89885c1797a718b0c\"\n      },\n      \"is_base_line\": 0,\n      \"type\": \"1\",\n      \"created_time\": 1233445566000\n    }\n  ],\n  \"total\": 0\n}"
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
