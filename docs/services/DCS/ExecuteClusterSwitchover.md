# ExecuteClusterSwitchover

集群分片倒换，适用于proxy和cluster实例

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instance/{{instance_id}}/groups/{{group_id}}/replications/{{node_id}}/async-switchover`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    分片ID
  --instance_id
    required    string    path    实例ID
  --node_id
    required    string    path    升级为主节点的节点ID
```

## 请求示例

```bash
hcloud DCS ExecuteClusterSwitchover --cli-profile=profileName --project_id=value --group_id=value --instance_id=value --node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    集群分片倒换的任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "8abf6e1e87bce0740187bd32748b0530"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "111400063",
  "error_msg": "Invalid {0} parameter in the request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
