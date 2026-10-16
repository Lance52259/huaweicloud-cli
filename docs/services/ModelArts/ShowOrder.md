# ShowOrder

查询订单详情接口用于获取指定订单的详细信息。该接口适用于以下场景：当需要查看订单的状态、金额、商品信息或处理订单相关问题时，用户可通过此接口获取订单的详细数据。使用该接口的前提条件是订单已存在且用户具有访问该订单的权限。调用接口成功后，系统将返回订单的详细信息，包括订单号、商品列表、金额、支付状态、下单时间等。若订单不存在、用户无权限访问或订单信息未正确配置，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/orders/{{order_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --order_name
    required    string    path    **参数解释**：订单ID。取值自订单列表返回的orderName字段。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ShowOrder --cli-profile=profileName --project_id=value --order_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**：订单关联的资源数量。
    **取值范围**：不涉及。
  items.[N].resourceName
    string    **参数解释**：资源的ID，取值自资源详情的metadata.name字段。
    **取值范围**：不涉及。
  items.[N].action
    string    **参数解释**：订单关联的资源变更动作类型。
    **取值范围**：可选值如下：
    - createPool：创建资源池。
    - deletePool：删除资源池。
    - createNode：创建节点。
    - deleteNode：删除节点，主要是包周期节点退订场景。
    - renew：续费。
    - toPeriodic：转包周期。
  items.[N].status
    string    **参数解释**：订单关联资源的变更状态。
    **取值范围**：可选值如下：
    - processing：处理中，资源正在处理中。
    - succeed：成功，资源处理成功。
    - failed：失败，资源处理失败。
  items.[N].beginTimestamp
    string    **参数解释**：资源开始变更时间戳，形如1744285793000，单位毫秒。
    **取值范围**：不涉及。
  items.[N].updateTimestamp
    string    **参数解释**：资源变更最后更新时间戳，形如1744285793000，单位毫秒。
    **取值范围**：不涉及。
  items.[N].message
    string    **参数解释**：资源变更的执行信息，如失败原因。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 4,
  "items": [
    {
      "action": "createPool",
      "begintimestamp": 1744285793000,
      "resourcename": "pool-9495-6f5da086876d4cd084d36f8bd3346036",
      "status": "succeed",
      "updatetimestamp": 1744286479000
    },
    {
      "action": "createNode",
      "begintimestamp": 1744286228000,
      "resourcename": "os-node-created-8jsnk",
      "status": "succeed",
      "updatetimestamp": 1744286479000
    },
    {
      "action": "createNode",
      "begintimestamp": 1744286228000,
      "resourcename": "os-node-created-lq4f8",
      "status": "succeed",
      "updatetimestamp": 1744286479000
    },
    {
      "action": "createNode",
      "begintimestamp": 1744286228000,
      "resourcename": "os-node-created-ggthb",
      "status": "succeed",
      "updatetimestamp": 1744286479000
    }
  ]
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
  "error_msg": "Order {name} not found."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
