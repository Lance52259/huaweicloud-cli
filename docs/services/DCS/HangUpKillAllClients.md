# HangUpKillAllClients

下发kill指定节点或实例的全部会话任务

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/clients/kill-all`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --kill_all_nodes
    optional    boolean    body    true：Kill实例全部节点的会话
    false: kill指定节点的全部会话
  --node_id
    optional    string    body    指定要kill全部会话的节点ID，kill_all_nodes为false时必填
```

## 请求示例

```bash
hcloud DCS HangUpKillAllClients --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"job_id\": 8abf6e1e824dfcb201824e02ee9a0015\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4957",
  "error_msg": "This operation is not allowed when the task is in the current state."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
