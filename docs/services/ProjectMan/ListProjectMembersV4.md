# ListProjectMembersV4

获取项目成员列表

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的数量,每页最多显示100条
  --offset
    optional    integer    query    分页索引，偏移量,offset是limit的整数倍，limit=10,offset=0,10,20...
```

## 请求示例

```bash
hcloud ProjectMan ListProjectMembersV4 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  members.[N].domain_id
    string    租户id
  members.[N].domain_name
    string    租户名
  members.[N].user_id
    string    用户id
  members.[N].user_name
    string    用户名
  members.[N].user_num_id
    integer    创建人numId
  members.[N].role_id
    integer    成员角色,
    -1 项目创建者,
    3 项目经理,
    4 开发人员,
    5 测试经理,
    6 测试人员,
    7 参与者,
    8 浏览者,
    9 运维经理
  members.[N].nick_name
    string    用户昵称
  members.[N].role_name
    string    用户角色
  members.[N].user_type
    string    用户类型,
    User iam用户,
    Federation 联邦账号,
  members.[N].forbidden
    integer    是否是禁用账号，1 禁用账号， 0非禁用账号
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"members\": [\n    {\n      \"domain_id\": \"4e919d73499648e3b0292cd3cbef806a\",\n      \"domain_name\": \"demo_user_name\",\n      \"user_id\": \"a360371833bf4c558f796fd707b44daf\",\n      \"user_name\": \"demo_user_name\",\n      \"user_num_id\": 4097,\n      \"role_id\": 7,\n      \"nick_name\": \"name\",\n      \"role_name\": \"项目创建者\",\n      \"user_type\": \"User\",\n      \"forbidden\": 0\n    }\n  ],\n  \"total\": 1\n}"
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
