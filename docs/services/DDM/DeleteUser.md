# DeleteUser

删除指定的DDM实例帐号，如果帐号关联了逻辑库，则对应的关联关系也会删除。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/instances/{{instance_id}}/users/{{username}}`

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
    required    string    path    要删除的DDM帐号名称。
```

## 请求示例

```bash
hcloud DDM DeleteUser --cli-profile=profileName --project_id=value --instance_id=value --username=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    DDM实例帐号名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "name": "ddmtest"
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
