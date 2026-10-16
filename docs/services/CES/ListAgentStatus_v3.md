# ListAgentStatus

插件状态查询，包括uniagent状态以及插件状态

- 云服务：CES（CES）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/agent-status/batch-query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_ids.[N]
    required    array<string>    body    机器实例id
  --extension_name
    optional    string    body    **参数解释**:
    插件名称，不传查所有插件
    **约束限制**:
    当前仅支持查询telescope插件
    **取值范围**:
    - telescope: 主机监控插件telescope
    **默认取值**:
    telescope
  --extension_status
    optional    string    body    **参数解释**:
    插件状态，不传查所有状态 
    **约束限制**:
    不涉及
    **取值范围**:
    - none: 未安装
    - running: 运行中
    - stopped：已停止
    - fault: 进程故障，应该运行的插件，没运行，属于客户端故障
    - unknown: 心跳故障，不上报心跳数据，属于连接丢失故障
    **默认取值**:
    不涉及
  --uniagent_status
    optional    string    body    **参数解释**:
    uniagent运行状态，不传值则查出所有状态
    **约束限制**:
    不涉及。
    **取值范围**:
    - none: 未安装
    - running: 运行中
    - silent: 静默状态，用于大规模插件异常时，紧急规避的一种措施，现象是kill掉telescope，只保留uniagent的心跳功能
    - unknown: 心跳故障，不上报心跳数据，属于连接丢失故障
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud CES ListAgentStatus/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES ListAgentStatus/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "extension_name": "value",
    "extension_status": "value",
    "instance_ids": [
      {}
    ],
    "uniagent_status": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CES ListAgentStatus/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agent_status.[N].instance_id
    string    **参数解释**:
    机器id
    **取值范围**:
    1到64个字符的字符串，且只包含字母、数字和连字符
  agent_status.[N].uniagent_status
    string    **参数解释**:
    uniagent运行状态
    **取值范围**:
    - none: 未安装
    - running: 运行中
    - silent: 静默状态，用于大规模插件异常时，紧急规避的一种措施，现象是kill掉telescope，只保留uniagent的心跳功能
    - unknown: 心跳故障，不上报心跳数据，属于连接丢失故障
  agent_status.[N].extensions.[N].name
    string    **参数解释**:
    插件名称
    **取值范围**:
    长度为[1,64]个字符
  agent_status.[N].extensions.[N].status
    string    **参数解释**:
     插件状态
    **取值范围**:
    - none: 未安装
    - running: 运行中
    - stopped: 已停止
    - fault: 故障（进程异常）
    - unknown: 故障（连接异常）
  agent_status.[N].extensions.[N].version
    string    **参数解释**:
    插件版本
    **取值范围**:
    长度为[1,32]个字符
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent_status": [
    {
      "extensions": [
        {
          "name": "telescope",
          "status": "none",
          "version": "2.5.6"
        }
      ],
      "instance_id": "111111111111",
      "uniagent_status": "none"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "taskmgr.0005",
  "error_msg": "Some content in message body is not correct."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "taskmgr.0003",
  "error_msg": "Authentication fails or the authentication information is not provided"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "taskmgr.0007",
  "error_msg": "The authentication information is incorrect or the service invoker does not have sufficient rights."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "taskmgr.0001",
  "error_msg": "Internal service error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
