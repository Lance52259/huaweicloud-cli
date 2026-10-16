# BatchUpdateAgent

该接口用于下发批量升级UniAgent任务。

- 云服务：AOM（AOM）
- 接口版本：v4
- 请求方式：`POST /v1/{{project_id}}/uniagent-console/upgrade/batch-upgrade`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agent_list.[N].agent_id
    required    string    body    agent ID唯一值。
  --agent_list.[N].inner_ip
    required    string    body    主机ip。
  --version
    required    string    body    UniAgent升级的版本号。
```

## 请求示例

```bash
hcloud AOM BatchUpdateAgent/v4 --cli-profile=profileName --project_id=value --agent_list.[N].agent_id=value --agent_list.[N].inner_ip=value --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  state
    boolean    执行状态：
    - true：成功下发任务。
    - false：失败下发任务。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "state": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.32000003",
  "error_msg": "Invalid parameter."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AOM.32000002",
  "error_msg": "No permission."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
