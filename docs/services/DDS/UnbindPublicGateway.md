# UnbindPublicGateway

为实例下的节点解绑公网网关。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/public-gateway`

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
  --node_id
    required    string    path    **参数解释：**
    需要绑定公网网关规则的节点ID。
    **约束限制：**
    集群实例选择mongos节点，副本集实例选择primary或者secondary节点。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud DDS UnbindPublicGateway --cli-profile=profileName --project_id=value --instance_id=value --node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    **参数解释：**
    实例ID。
    **取值范围：**
    不涉及。
  instance_name
    string    **参数解释：**
    实例名称。
    **取值范围：**
    不涉及。
  node_id
    string    **参数解释：**
    节点ID。
    **取值范围：**
    不涉及。
  node_name
    string    **参数解释：**
    节点名称。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_id": "9136fd2a9fcd405ea4674276ce36dae8in02",
  "instance_name": "dds-4352",
  "node_id": "52a4c096bb1f455d8d866956a959519eno02",
  "node_name": "dds-4352_replica_node_1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
