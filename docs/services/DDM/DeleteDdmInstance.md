# DeleteDdmInstance

删除指定的DDM实例，释放该实例的所有资源。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`DELETE /v3/{{project_id}}/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID。
  --delete_dn_data
    optional    boolean    query    是否同时删除关联后端数据库实例上存储的数据。
    
    - 取值true：删除。
    - 取值为空或false：不删除。
    默认值为空。
```

## 请求示例

```bash
hcloud DDM DeleteDdmInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  [N].job_id
    string    **参数解释**：
    
    工作流ID。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "075fabcf-c4f0-4dc3-a734-65449f5cd277"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.290015",
  "error_msg": "Failed to process the request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
