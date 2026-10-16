# UpdateInstanceSecurityGroup

修改DDM实例安全组。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/instances/{{instance_id}}/modify-security-group`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID
  --security_group_id
    required    string    body    安全组ID，默认值为原安全组ID，可根据需要判断是否修改安全组ID
```

## 请求示例

```bash
hcloud DDM UpdateInstanceSecurityGroup --cli-profile=profileName --project_id=value --instance_id=value --security_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  security_group_id
    string    安全组ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "security_group_id": "035b70ed-319b-4086-9fd7-62a2e8548b2e"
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
