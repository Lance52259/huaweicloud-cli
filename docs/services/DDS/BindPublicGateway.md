# BindPublicGateway

为实例下的节点绑定公网网关。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/public-gateway`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --external_service_port
    required    integer    body    **参数解释：**
    弹性公网IP对外提供服务的端口号。
    **约束限制：**
    不涉及。
    **取值范围：**
    1~65535。
    **默认取值：**
    不涉及。
  --nat_gateway_id
    required    string    body    **参数解释：**
    公网NAT网关实例的ID。可以调用“查询公网NAT网关列表”接口获取。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --public_ip_id
    required    string    body    **参数解释：**
    弹性公网IP的ID。可以调用“查询弹性公网IP列表”接口获取。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DDS BindPublicGateway --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS BindPublicGateway --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "external_service_port": 8635,
    "nat_gateway_id": "cda3a125-2406-456c-a11f-598e10578541",
    "public_ip_id": "45da4782-e0c8-4aa4-a290-b8740014f710"
  },
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DDS BindPublicGateway --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
  nat_gateway_id
    string    **参数解释：**
    公网NAT网关实例的ID。
    **取值范围：**
    不涉及。
  public_ip_id
    string    **参数解释：**
    弹性公网IP的ID。
    **取值范围：**
    不涉及。
  external_service_port
    integer    **参数解释：**
    弹性公网IP对外提供服务的端口号。
    **取值范围：**
    1~65535。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "external_service_port": 8635,
  "instance_id": "9136fd2a9fcd405ea4674276ce36dae8in02",
  "instance_name": "dds-4352",
  "nat_gateway_id": "cda3a125-2406-456c-a11f-598e10578541",
  "node_id": "52a4c096bb1f455d8d866956a959519eno02",
  "node_name": "dds-4352_replica_node_1",
  "public_ip_id": "45da4782-e0c8-4aa4-a290-b8740014f710"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
