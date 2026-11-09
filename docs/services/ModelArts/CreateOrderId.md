# CreateOrderId

创建资源池订单ID接口用于生成资源池申请的订单标识。该接口适用于以下场景：当用户需要申请新资源池时（如业务扩展、资源不足或临时资源需求），可通过此接口提交按需转包周期订单的创建请求。使用该接口的前提条件是用户需具备资源申请权限，提交的资源池配置参数（如资源类型、容量、周期等）需符合系统校验规则，且当前仅支持按需转包周期订单类型。订单创建成功后，系统将生成唯一订单ID并触发后续资源分配流程，同时记录操作日志。若用户权限不足、配置参数缺失/冲突（如容量超出配额）、订单类型不支持或系统资源不足，接口将返回对应错误码及提示信息，且不会生成订单ID或占用资源。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/pools/{{name}}/orderid`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    path    **参数解释**：资源池ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --actionType
    optional    string    query    **参数解释**：订单操作类型。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - toPeriod：按需转包周期，默认值
    **默认取值**：不涉及。
  --workspaceId
    optional    string    query    **参数解释**：工作空间ID，默认是0。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --actionType
    optional    string    body    **参数解释**：订单类型。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateOrderId --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateOrderId --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "actionType": "string"
  },
  "path": {
    "name": "value",
    "project_id": "value"
  },
  "query": {
    "actionType": "value",
    "workspaceId": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts CreateOrderId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：订单ID。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "orderId": "0123456789"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "ModelArts.50015000",
  "error_msg": "Pool already exists."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
