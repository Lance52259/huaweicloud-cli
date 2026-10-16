# ListAvailableZones

在创建实例时，需要配置实例所在的可用区ID，可通过该接口查询可用区的ID。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/available-zones`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud RocketMQ ListAvailableZones --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  region_id
    string    **参数解释**：
    区域ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  available_zones.[N].soldOut
    boolean    **参数解释**：
    是否售罄。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：售罄。
    - false：未售罄。
    **默认取值**：
    不涉及。
  available_zones.[N].id
    string    **参数解释**：
    可用区ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  available_zones.[N].code
    string    **参数解释**：
    可用区编码。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  available_zones.[N].name
    string    **参数解释**：
    可用区名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  available_zones.[N].port
    string    **参数解释**：
    可用区端口号。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  available_zones.[N].resource_availability
    string    **参数解释**：
    分区上是否还有可用资源。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  available_zones.[N].default_az
    boolean    **参数解释**：
    是否为默认可用区。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：默认可用区
    - false：不是默认可用区
    **默认取值**：
    不涉及。
  available_zones.[N].remain_time
    integer    **参数解释**：
    剩余时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  available_zones.[N].ipv6_enable
    boolean    **参数解释**：
    是否支持IPv6。[华为云Stack不支持此参数。](tag:hcs,hcs_oemout)
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：支持
    - false：不支持
    **默认取值**：
    不涉及。
  available_zones.[N].mode
    string    **参数解释**：
    AZ模式。
    **取值范围**：
    - dedicated：边缘AZ
    - shared：本地AZ
    - center：中心AZ
  available_zones.[N].scope
    string    **参数解释**：
    可用区分组。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "available_zones": [
    {
      "code": "string",
      "default_az": true,
      "id": "string",
      "ipv6_enable": true,
      "mode": "string",
      "name": "string",
      "port": "string",
      "remain_time": 0,
      "resource_availability": "string",
      "scope": "string",
      "soldOut": true
    }
  ],
  "region_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
