# ListAgentInvocations

查询Agent任务列表

- 云服务：CES（CES）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/agent-invocations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    optional    string    query    **参数解释**:
    主机id
    **约束限制**:
    不涉及
    **取值范围**:
    1到64个字符的字符串，且只包含字母、数字和连字符
    **默认取值**:
    不涉及
  --instance_type
    optional    string    query    **参数解释**:
    主机类型，仅支持ECS弹性云服务器和BMS裸金属服务器
    **约束限制**:
    不涉及
    **取值范围**:
    - ECS: 弹性云服务器
    - BMS：裸金属服务器
    **默认取值**:
    不涉及
  --invocation_id
    optional    string    query    **参数解释**:
    任务id
    **约束限制**:
    不涉及
    **取值范围**:
    以字母或数字开头，后续可包含字母、数字、下划线或连字符的字符串，长度至少为 1
    **默认取值**:
    不涉及
  --invocation_target
    optional    string    query    **参数解释**:
    任务对象, 支持telescope监控
    **约束限制**:
    不涉及。
    **取值范围**:
    - telescope: 主机监控插件telescope
    **默认取值**:
    telescope。
  --invocation_type
    optional    string    query    **参数解释**:
    任务类型, 仅包含：INSTALL安装, UPDATE升级, ROLLBACK回退，RETRY重试，SET_REMOTE_INSTALLER设置远程安装主机，REMOTE_INSTALL执行远程安装。
    **约束限制**:
    不涉及。
    **取值范围**:
    - INSTALL：安装
    - UPDATE：升级
    - ROLLBACK：回退
    - RETRY：重试
    - SET_REMOTE_INSTALLER：设置远程安装主机
    - REMOTE_INSTALL：执行远程安装
    **默认取值**:
    不涉及
  --limit
    optional    integer    query    **参数解释**:
    分页大小。
    **约束限制**:
    不涉及。
    **取值范围**:
    数字范围为[1,100]
    **默认取值**:
    100
  --offset
    optional    integer    query    **参数解释**:
    分页偏移量
    **约束限制**:
    不涉及
    **取值范围**:
    数字范围为[0,9999999999999]
    **默认取值**:
    0
```

## 请求示例

1. 执行 `hcloud CES ListAgentInvocations/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES ListAgentInvocations/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "instance_id": "value",
    "instance_type": "value",
    "invocation_id": "value",
    "invocation_target": "value",
    "invocation_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CES ListAgentInvocations/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  invocations.[N].invocation_id
    string    **参数解释**:
    任务id
    **取值范围**:
    以字母或数字开头，后续可以包含字母、数字、下划线（_）或连字符（-），长度至少为1，且不允许出现其他字符
  invocations.[N].instance_id
    string    **参数解释**:
    主机id
    **取值范围**:
    1到64个字符的字符串，且只包含字母、数字和连字符
  invocations.[N].instance_name
    string    **参数解释**:
    主机名称
    **取值范围**:
    字符串长度范围为[1,128]
  invocations.[N].instance_type
    string    **参数解释**:
    主机类型，仅支持ECS弹性云服务器和BMS裸金属服务器
    **取值范围**:
    - ECS: 弹性云服务器
    - BMS：裸金属服务器
  invocations.[N].intranet_ips.[N]
    array<string>    **参数解释**:
    内网ip列表
  invocations.[N].elastic_ips.[N]
    array<string>    **参数解释**:
    弹性公网ip列表
  invocations.[N].invocation_type
    string    **参数解释**:
    任务类型
    **取值范围**:
    - INSTALL：安装
    - UPDATE：升级
    - ROLLBACK：回滚
    - RETRY：重试
    - SET_REMOTE_INSTALLER：设置远程安装主机
    - REMOTE_INSTALL：执行远程安装
  invocations.[N].invocation_status
    string    **参数解释**:
    任务状态
    **取值范围**:
    - PENDING：待执行
    - RUNNING：运行中
    - TIMEOUT：超时
    - FAILED：失败
    - SUCCEEDED：成功
    - CANCELED：取消
    - ROLLBACKED：已回退
  invocations.[N].invocation_target
    string    **参数解释**:
    任务对象, 支持telescope监控
    **取值范围**:
    - telescope: 主机监控插件telescope
  invocations.[N].create_time
    integer    **参数解释**:
    任务创建时间
    **取值范围**:
    数字范围为[1111111111111,9999999999999]
  invocations.[N].update_time
    integer    **参数解释**:
    任务更新时间
    **取值范围**:
    数字范围为[1111111111111,9999999999999]
  invocations.[N].current_version
    string    **参数解释**:
    当前版本
    **取值范围**:
    字符串长度范围为[1,64]
  invocations.[N].target_version
    string    **参数解释**:
    目标版本
    **取值范围**:
    字符串长度范围为[1,64]
  invocations.[N].result_msg
    string    **参数解释**:
    任务执行结果信息
    **取值范围**:
    字符串长度范围为[1,5000]
  count
    integer    **参数解释**:
    任务列表总量
    **取值范围**:
    数字范围为[0,9999999999999]
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "invocations": [
    {
      "create_time": 1678070008306,
      "current_version": "2.5.1",
      "elastic_ips": [
        "1.xx.xx.1"
      ],
      "instance_id": "instancexxx001",
      "instance_name": "xxxx",
      "instance_type": "ECS",
      "intranet_ips": [
        "10.xxx.xx.1"
      ],
      "invocation_id": "invocationxxx001",
      "invocation_status": "RUNNING",
      "invocation_target": "telescope",
      "invocation_type": "INSTALL",
      "result_msg": "xxx",
      "target_version": "2.6.1",
      "update_time": 1678070008306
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
