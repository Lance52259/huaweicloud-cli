# ShowSessionSummaryUseOpsTunnel

查询会话统计概要信息。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/session/statistic/session-summary`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --use_ops_tunnel
    required    boolean    query    **参数解释**:
    是否走紧急通道。
    **约束限制**:
    不涉及。
    **取值范围**:
    - true：走紧急通道
    - false：不走紧急通道
    
    **默认取值**:
    false。
  --component_id
    optional    string    query    **参数解释**:
    组件ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --node_id
    optional    string    query    **参数解释**:
    节点ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss ShowSessionSummaryUseOpsTunnel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ShowSessionSummaryUseOpsTunnel --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "component_id": "value",
    "node_id": "value",
    "use_ops_tunnel": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforopenGauss ShowSessionSummaryUseOpsTunnel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  active_count
    integer    **参数解释**:
    活跃会话数量。
    **取值范围**:
    不涉及。
  total_count
    integer    **参数解释**:
    会话总数量。
    **取值范围**:
    不涉及。
  max_query_time_cost
    integer    **参数解释**:
    最大SQL执行时间。单位：秒。
    **取值范围**:
    不涉及。
  max_transaction_time_cost
    integer    **参数解释**:
    最大事务执行时间。单位：秒。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "active_count": 55,
  "max_query_time_cost": 10,
  "max_transaction_time_cost": 2,
  "total_count": 100
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
