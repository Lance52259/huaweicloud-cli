# UpdateEntityConfiguration

修改指定实例的参数，可以是实例，组，节点的参数模板。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释：**
    实例ID，可以调用“查询实例列表和详情-QueryingInstancesandDetails”接口获取。如果未申请实例，可以调用“创建实例-CreatingaDBInstance”接口创建。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --entity_id
    required    string    body    **参数解释：**
    实例ID或组ID或节点ID。可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
    **约束限制：**
    不涉及。
    **取值范围：**
    - 当变更的实例类型是集群，如果变更的是shard组或者config组的参数模板，传值为组ID。如果变更的是mongos节点的参数模板，传值为节点ID。
    - 当变更的实例类型是副本集或单节点，传值为实例ID。
    **默认取值：**
    不涉及。
  --parameter_values.{*}
    required    string    body    **参数解释：**
    参数名和参数值映射关系。用户可以基于默认参数模板的参数，自定义的参数值。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud DDS UpdateEntityConfiguration --cli-profile=profileName --project_id=value --instance_id=value --entity_id=value --parameter_values.{*}=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释：**
    修改实例参数的异步任务ID。
    **取值范围：**
    不涉及。
  restart_required
    boolean    **参数解释：**
    参数修改涉及范围（实例，组，节点）否需要重启。
    **取值范围：**
    - 取值为false，不需要重启。
    - 取值为true，需要重启。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "bf26cf3c-d046-4080-bb45-f114be7afa5f",
  "result_required": false
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
