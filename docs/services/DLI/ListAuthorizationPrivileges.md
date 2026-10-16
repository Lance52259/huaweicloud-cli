# ListAuthorizationPrivileges

获取对象赋权用户的权限信息

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/authorization/privileges`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --object
    required    string    query    授权对象，和授权接口中的object对应
    "jobs.flink.flink作业ID"，查询指定的作业。
    "groups.程序包组名"，查询指定的程序包组。
    "resources.程序包名"，查询指定程序包。
```

## 请求示例

```bash
hcloud DLI ListAuthorizationPrivileges --cli-profile=profileName --project_id=value --object=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "",
  "object_name": "9561",
  "object_type": "flink",
  "privileges": [
    {
      "is_admin": true,
      "privileges": [
        "ALL"
      ],
      "user_name": "ei_dlics_d00352431"
    },
    {
      "is_admin": false,
      "privileges": [
        "GET"
      ],
      "user_name": "user1"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.0001",
  "error_msg": "user input validation failed, object_type sql or spark is not supported now"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
