# DeleteInstance

删除指定的DDM实例，释放该实例的所有资源。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID。
  --delete_rds_data
    optional    string    query    是否同时删除关联后端数据库实例上存储的数据。
    
    - 取值为空或“true”：删除。
    - 取值为“false”：不删除。
    默认值为空。
```

## 请求示例

```bash
hcloud DDM DeleteInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    DDM实例ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "9608ce63-bf66-4342-be8a-44f9b6b15d54"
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
