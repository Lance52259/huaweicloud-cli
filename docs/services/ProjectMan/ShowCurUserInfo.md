# ShowCurUserInfo

获取当前用户信息

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/user`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud ProjectMan ShowCurUserInfo --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain_id
    string    租户id
  domain_name
    string    租户名
  user_num_id
    integer    用户数字id
  user_id
    string    用户id
  user_name
    string    用户名
  nick_name
    string    用户昵称
  created_time
    integer    创建时间
  updated_time
    integer    更新时间
  gender
    string    性别
  user_type
    string    用户类型,
    User 云用户,
    Federation 联邦账号,
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"domain_id\": \"4e919d73499648e3b0292cd3cbef806a\",\n  \"domain_name\": \"demo_user_name\",\n  \"user_num_id\": \"4060\",\n  \"user_id\": \"a360371833bf4c558f796fd707b44daf\",\n  \"user_name\": \"demo_user_name\",\n  \"nick_name\": \"我的名字要非常非常长才能测出问题\",\n  \"created_time\": \"1562318865000\",\n  \"updated_time\": \"1598074854000\",\n  \"gender\": \"male\",\n  \"user_type\": \"User\"\n}"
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
