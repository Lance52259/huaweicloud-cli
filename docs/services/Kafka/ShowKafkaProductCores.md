# ShowKafkaProductCores

查询Kafka产品规格核数。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/kafka/products/cores`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --broker_num
    required    string    query    **参数解释**：
    broker数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    - Kafka实例规格为kafka.2u4g.single.small时，代理数建议取值范围1。
    - Kafka实例规格为kafka.2u4g.single时，代理数建议取值范围1。
    [- Kafka实例规格为kafka.2u4g.cluster.small时，代理数取值范围3-30。](tag:hws,hws_hk,hws_eu,dt,ax)
    - Kafka实例规格为kafka.2u4g.cluster时，代理数取值范围3-30。
    - Kafka实例规格为kafka.4u8g.cluster时，代理数取值范围3-30。
    - Kafka实例规格为kafka.8u16g.cluster时，代理数取值范围3-50。
    - Kafka实例规格为kafka.12u24g.cluster时，代理数取值范围3-50。
    - Kafka实例规格为kafka.16u32g.cluster时，代理数取值范围3-50。
    **默认取值**：
    不涉及。
  --product_id
    required    string    query    **参数解释**：
    产品ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    - s6.2u4g.single.small：规格kafka.2u4g.single.small的产品ID。
    - c6.2u4g.single：规格kafka.2u4g.single的产品ID。
    [- s6.2u4g.cluster.small：规格kafka.2u4g.cluster.small的产品ID。](tag:hws,hws_hk,hws_eu,dt,ax)
    - c6.2u4g.cluster：规格kafka.2u4g.cluster的产品ID。
    - c6.4u8g.cluster：规格kafka.4u8g.cluster的产品ID。
    - c6.8u16g.cluster：规格kafka.8u16g.cluster的产品ID。
    - c6.12u24g.cluster：规格kafka.12u24g.cluster的产品ID。
    - c6.16u32g.cluster：规格kafka.16u32g.cluster的产品ID。
    
    **默认取值**：
    不涉及。
  --instance_id
    optional    string    query    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。实例ID非必填项，只有填写实例ID响应体才会返回total_extend_storage_space。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud Kafka ShowKafkaProductCores --cli-profile=profileName --broker_num=value --product_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  core_num
    integer    **参数解释**：
    核数。
    **取值范围**：
    不涉及。
  total_extend_storage_space
    integer    **参数解释**：
    预估存储空间，当填写的broker_num小于等于当前实例真实值时，显示为当前实例的存储空间。如果填写的broker_num大于当前实例真实值时，显示为所填写broker_num时实例的预估存储空间。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "core_num": 100,
  "total_extend_storage_space": 300
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
