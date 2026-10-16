# ListCoreGatewayQuotas

获取当前认证账号的有效配额信息，包括配额类型、最小值、最大值、配额值和已使用数量。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/core/gateway-quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --gateway_id
    optional    string    query    **参数解释：**
    网关的唯一标识符。
    网关ID获取方式：
    1. 进入AgentArts平台，在左侧导航栏选择“开发中心 > 组件库 ”，选择“网关”页签。
    2. 在网关列表中“网关名称/ID”处复制网关ID即可。
    **约束限制：**
    不涉及。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    返回的最大结果数。
    **约束限制：**
    不涉及。
    **取值范围：**
    int32，取值范围为1-2条。
    **默认取值：**
    2
  --offset
    optional    integer    query    **参数解释：**
    返回结果偏移量。
    **约束限制：**
    不涉及。
    **取值范围：**
    int32，取值范围为0-100000条。
    **默认取值：**
    0
```

## 请求示例

```bash
hcloud AgentArts ListCoreGatewayQuotas --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.[N].type
    string    **参数解释：**
    配额类型。
    **取值范围：**
    - `gateway_count`: 网关数量配额，当指定gateway id时，不返回该类型的配额详情。
    - `target_count_per_gateway`: 每个网关的目标服务数量配额，仅当指定了gateway id时，才会返回该类型的配额详情。
  quotas.[N].min
    integer    **参数解释：**
    最小允许值。
    **取值范围：**
    取值为 1-10000个。
  quotas.[N].max
    integer    **参数解释：**
    最大允许值。
    **取值范围：**
    取值为 1-10000个。
  quotas.[N].quota
    integer    **参数解释：**
    当前配置的配额值。
    **取值范围：**
    取值为 1-10000个。
  quotas.[N].used
    integer    **参数解释：**
    已使用数量（实时计算）。
    **取值范围：**
    取值为 0-10000个。
  size
    integer    **参数解释：**
    当前页返回的配额数量。
    **取值范围：**
    取值为 0-2个。
  total
    integer    **参数解释：**
    配额总数。
    **取值范围：**
    取值为 0-2个。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": [
    {
      "max": 100,
      "min": 1,
      "quota": 20,
      "type": "gateway_count",
      "used": 5
    }
  ],
  "size": 1,
  "total": 1
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.02000500",
  "error_msg": "内部服务器错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
