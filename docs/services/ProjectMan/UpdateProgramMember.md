# UpdateProgramMember

成员信息变更

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v4/programs/{{program_id}}/members/{{member_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --member_id
    required    string    path    用户32位的id,对应user_id
  --program_id
    required    string    path    项目空间id（提出或归属），32位的uuid
  --role_id
    required    string    body    用户角色id,36为uuid
```

## 请求示例

```bash
hcloud ProjectMan UpdateProgramMember --cli-profile=profileName --member_id=value --program_id=value --role_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  program_id
    string    项目空间id
  user_id
    string    用户id
  user_name
    string    用户名
  role_name
    string    角色名称,系统默认创建的角色有，admin 项目空间所有者  manager 空间管理者, member 空间普通成员
  role_id
    string    角色id
  domain_name
    string    租户名
  domain_id
    string    租户id
  nick_name
    string    昵称
  user_type
    string    用户类型 User（华为云）|Federation（云联邦）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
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
