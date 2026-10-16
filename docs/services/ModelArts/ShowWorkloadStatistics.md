# ShowWorkloadStatistics

查询专属资源池作业统计信息接口用于获取指定专属资源池中作业的统计信息。该接口适用于以下场景：当需要了解专属资源池中作业的整体运行情况、资源使用效率或作业状态分布时，用户可通过此接口获取统计信息。使用该接口的前提条件是专属资源池已存在且用户具有相应的权限（如管理员权限或资源管理权限）。调用接口成功后，系统将返回专属资源池中作业的统计信息，包括作业总数、运行中作业数、完成作业数、资源使用率等数据。若专属资源池不存在、用户无权限操作或资源池当前不可用，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/statistics/pools/{{pool_name}}/workloads`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_name
    required    string    path    **参数解释**：作业所属的资源池。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ShowWorkloadStatistics --cli-profile=profileName --project_id=value --pool_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  statistics.total
    integer    **参数描述**：统计信息列表数量。
    **取值范围**：不涉及。
  statistics.items.[N].type
    string    **参数描述**： 作业类型。
    **取值范围**： 可选值如下：
    - train：训练作业
    - infer：推理作业
    - notebook：Notebook作业
  statistics.items.[N].total
    integer    **参数描述**： 作业个数。
    **取值范围**： 不涉及。
  statistics.items.[N].status.Queue
    integer    **参数描述**： 排队中的作业个数。
    **取值范围**： 不涉及。
  statistics.items.[N].status.Pending
    integer    **参数描述**： 等待中的作业个数。
    **取值范围**： 不涉及。
  statistics.items.[N].status.Abnormal
    integer    **参数描述**： 异常的作业个数。
    **取值范围**： 不涉及。
  statistics.items.[N].status.Terminating
    integer    **参数描述**： 终止中的作业个数。
    **取值范围**： 不涉及。
  statistics.items.[N].status.Creating
    integer    **参数描述**： 创建中的作业个数。
    **取值范围**： 不涉及。
  statistics.items.[N].status.Running
    integer    **参数描述**： 运行中的作业个数。
    **取值范围**： 不涉及。
  statistics.items.[N].status.Completed
    integer    **参数描述**： 已完成的作业个数。
    **取值范围**： 不涉及。
  statistics.items.[N].status.Terminated
    integer    **参数描述**： 已终止的作业个数。
    **取值范围**： 不涉及。
  statistics.items.[N].status.Failed
    integer    **参数描述**：运行失败的作业个数。
    **取值范围**： 不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "statistics": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ModelArts.50015001",
  "error_msg": "Pool {name} not found."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
