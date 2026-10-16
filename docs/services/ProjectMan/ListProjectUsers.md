# ListProjectUsers

查询项目下的所有用户

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v1/ipdprojectservice/projects/{{project_id}}/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud ProjectMan ListProjectUsers --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message
    string    返回信息
  result.[N].user_id
    string    用户ID。
  result.[N].user_num_id
    integer    用户短ID。
  result.[N].user_name
    string    用户名称。
  result.[N].domain_id
    string    用户所属域ID。
  result.[N].domain_name
    string    租户名称。
  result.[N].nick_name
    string    用户昵称。
  result.[N].role_id
    string    角色ID，用户在项目中具有多个角色时用英文逗号分隔。
  result.[N].role_name
    string    用户角色名称，多个角色用英文逗号分隔。
  result.[N].role_code
    string    用户角色编码，多个角色用英文逗号分隔。
  status
    string    返回状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"success\",\n    \"message\": null,\n    \"result\": [\n        {\n            \"user_id\": \"a360371833bf4c558f796fd70888888\",\n            \"user_num_id\": 4091,\n            \"user_name\": \"devcloud_devcloud_s3812_01\",\n            \"domain_id\": \"4e919d73499648e3b0292cd3c8888888\",\n            \"domain_name\": \"devcloud_devcloud_s3812_01\",\n            \"nick_name\": \"test\"\n        }\n    ]\n}"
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
