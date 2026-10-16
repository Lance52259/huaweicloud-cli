# DetachProtectedInstanceReplication

将指定的复制对从指定的保护实例上卸载。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/protected-instances/{{protected_instance_id}}/detachreplication/{{replication_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --protected_instance_id
    required    string    path    保护实例的ID。
  --replication_id
    required    string    path    复制对的ID。
```

## 请求示例

```bash
hcloud SDRS DetachProtectedInstanceReplication --cli-profile=profileName --project_id=value --protected_instance_id=value --replication_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    成功返回jobId信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "0000000062db92d70162db921dgf00bb"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
