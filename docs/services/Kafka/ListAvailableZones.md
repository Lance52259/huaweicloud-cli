# ListAvailableZones

在创建实例时，需要配置实例所在的可用区ID，可通过该接口查询可用区的ID。

- 云服务：Kafka（Kafka）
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
hcloud Kafka ListAvailableZones --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  region_id
    string    **参数解释**：
    区域ID。
    **取值范围**：
    不涉及。
  available_zones.[N].soldOut
    boolean    **参数解释**：
    是否售罄。
    **取值范围**：
    - true：售罄
    - false：没有售罄
  available_zones.[N].id
    string    **参数解释**：
    可用区ID。
    **取值范围**：
    不涉及
  available_zones.[N].code
    string    **参数解释**：
    可用区编码。
    **取值范围**：
    不涉及
  available_zones.[N].name
    string    **参数解释**：
    可用区名称。
    **取值范围**：
    不涉及
  available_zones.[N].port
    string    **参数解释**：
    可用区端口号。
    **取值范围**：
    不涉及
  available_zones.[N].resource_availability
    string    **参数解释**：
    可用区上是否还有可用资源。
    **取值范围**：
    - true：有可用资源
    - false：无可用资源
  available_zones.[N].default_az
    boolean    **参数解释**：
    是否为默认可用区。
    **取值范围**：
    - true：默认可用区
    - false：不是默认可用区
  available_zones.[N].remain_time
    integer    **参数解释**：
    剩余时间，以Unix时间戳显示。
    **取值范围**：
    不涉及
  available_zones.[N].ipv6_enable
    boolean    **参数解释**：
    是否支持IPv6。[华为云Stack不支持此参数。](tag:hcs) 
    **取值范围**：
    - true：支持
    - false：不支持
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
      "name": "string",
      "port": "string",
      "remain_time": 0,
      "resource_availability": "string",
      "soldOut": true
    }
  ],
  "region_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
