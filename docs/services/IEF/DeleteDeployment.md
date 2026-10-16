# DeleteDeployment

删除应用部署

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`DELETE /v3/{{project_id}}/edgemgr/deployments/{{deployment_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --deployment_id
    required    string    path    应用部署ID
  --force_delete
    optional    string    query    是否强制删除。默认为false。
    如果强制删除，则会忽略边缘节点是否有残留应用，直接删除云端应用。
    如果不强制删除，则会等待边缘节点的应用删除成功后，再删除云端应用。
```

## 请求示例

```bash
hcloud IEF DeleteDeployment --cli-profile=profileName --project_id=value --deployment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 204）字段：

```text
  error_code
    string    错误码
  error_msg
    string    错误描述信息
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IEF.100100",
  "error_msg": "query force delete error"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "IEF.120001",
  "error_msg": "the database operation has error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
