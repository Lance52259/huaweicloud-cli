# SwitchSsl

为实例设置SSL数据加密。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/switch-ssl`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID。
  --ssl_enabled
    required    boolean    body    true:  打开
    false: 关闭
```

## 请求示例

```bash
hcloud DDM SwitchSsl --cli-profile=profileName --project_id=value --instance_id=value --ssl_enabled=true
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
