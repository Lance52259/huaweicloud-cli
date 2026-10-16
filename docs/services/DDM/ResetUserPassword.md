# ResetUserPassword

重置现有DDM帐号的密码。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/users/{{username}}/password`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID。
  --username
    required    string    path    需要修改的DDM帐号名称。
  --password
    required    string    body    重置后的新密码。
```

## 请求示例

```bash
hcloud DDM ResetUserPassword --cli-profile=profileName --project_id=value --instance_id=value --username=value --password=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    操作是否成功。
  instance_id
    string    DDM实例ID。
  user_name
    string    DDM账号名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67",
  "success": true,
  "user_name": "ddmtest"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
