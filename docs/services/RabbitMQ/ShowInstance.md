# ShowInstance

查询指定实例的详细信息。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用[查询所有实例列表](ListInstancesDetails.xml)接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud RabbitMQ ShowInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_user
    string    **参数解释**：
    认证用户名。
    **取值范围**：
    不涉及。
  broker_num
    integer    **参数解释**：
    代理个数。
    **取值范围**：
    - 1
    - 3
    - 5
    - 7
  name
    string    **参数解释**：
    实例名称。
    **取值范围**：
    不涉及。
  engine
    string    **参数解释**：
    消息引擎类型。
    **取值范围**：
    rabbitmq：RabbitMQ引擎。
  engine_version
    string    **参数解释**：
    消息引擎版本。
    **取值范围**：
    [- 3.8.35](tag:hws,hws_hk,hws_eu,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,ax,srg)
    [- 3.12.13](tag:srg)
    [- 3.13.7](tag:dt)
    [- AMQP-0-9-1](tag:hws,hws_hk,hws_eu)
  specification
    string    **参数解释**：
    实例规格。
    **取值范围**：
    - 单机实例：返回vm规格。
    - 集群实例：返回vm规格和节点数。
  storage_space
    integer    **参数解释**：
    消息存储空间，单位：GB。
    **取值范围**：
    不涉及。
  used_storage_space
    integer    **参数解释**：
    已使用的消息存储空间，单位：GB。
    **取值范围**：
    不涉及。
  dns_enable
    boolean    **参数解释**：
    实例是否开启域名访问功能。
    **取值范围**：
    - true：开启
    - false：未开启
  connect_address
    string    **参数解释**：
    实例内网连接IP地址。
    **取值范围**：
    不涉及。
  connect_domain_name
    string    **参数解释**：
    实例内网连接域名。
    **取值范围**：
    不涉及。
  public_connect_address
    string    **参数解释**：
    实例公网连接IP地址。
    **取值范围**：
    不涉及。
  public_connect_domain_name
    string    **参数解释**：
    实例公网连接域名。
    **取值范围**：
    不涉及。
  port
    integer    **参数解释**：
    实例连接端口。
    **取值范围**：
    不涉及。
  status
    string    **参数解释**：
    实例状态。
    **取值范围**：
    [详细状态说明请参考[实例状态说明](rabbitmq-api-180514012.xml)](tag:hws,hws_eu,hws_hk,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,ax,dt)[详细状态说明请参考[实例状态说明](kafka-api-180514012.xml)](tag:hcs)。
  description
    string    **参数解释**：
    实例描述。
    **取值范围**：
    不涉及。
  instance_id
    string    **参数解释**：
    实例ID。
    **取值范围**：
    不涉及。
  resource_spec_code
    string    **参数解释**：
    资源规格标识。
    **取值范围**：
    -[ dms.instance.rabbitmq.single.c3.2u4g：RabbitMQ单机，vm规格2u4g
    - dms.instance.rabbitmq.single.c3.4u8g：RabbitMQ单机，vm规格4u8g
    - dms.instance.rabbitmq.single.c3.8u16g：RabbitMQ单机，vm规格8u16g
    - dms.instance.rabbitmq.single.c3.16u32g：RabbitMQ单机，vm规格16u32g
    - dms.instance.rabbitmq.cluster.c3.4u8g.3：RabbitMQ集群，vm规格4u8g，3个节点
    - dms.instance.rabbitmq.cluster.c3.4u8g.5：RabbitMQ集群，vm规格4u8g，5个节点
    - dms.instance.rabbitmq.cluster.c3.4u8g.7：RabbitMQ集群，vm规格4u8g，7个节点
    - dms.instance.rabbitmq.cluster.c3.8u16g.3：RabbitMQ集群，vm规格8u16g，3个节点
    - dms.instance.rabbitmq.cluster.c3.8u16g.5：RabbitMQ集群，vm规格8u16g，5个节点
    - dms.instance.rabbitmq.cluster.c3.8u16g.7：RabbitMQ集群，vm规格8u16g，7个节点
    - dms.instance.rabbitmq.cluster.c3.16u32g.3：RabbitMQ集群，vm规格16u32g，3个节点
    - dms.instance.rabbitmq.cluster.c3.16u32g.5：RabbitMQ集群，vm规格16u32g，5个节点
    - dms.instance.rabbitmq.cluster.c3.16u32g.7：RabbitMQ集群，vm规格16u32g，7个节点](tag:hws,hws_eu,hws_hk,ctc,g42,hk_g42,tm,hk_tm,sbc,ax,hk_sbc,dt)
  charging_mode
    integer    **参数解释**：
    付费模式。
    **取值范围**：
    - 1：按需计费。
    - 0：包年/包月计费。
  vpc_id
    string    **参数解释**：
    VPC ID。
    **取值范围**：
    不涉及。
  vpc_name
    string    **参数解释**：
    VPC的名称。
    **取值范围**：
    不涉及。
  created_at
    string    **参数解释**：
    完成创建时间。格式为时间戳，指从格林威治时间 1970年01月01日00时00分00秒起至指定时间的偏差总毫秒数。
    **取值范围**：
    不涉及。
  user_id
    string    **参数解释**：
    用户ID。
    **取值范围**：
    不涉及。
  user_name
    string    **参数解释**：
    用户名。
    **取值范围**：
    不涉及。
  order_id
    string    **参数解释**：
    订单ID，只有在包周期计费时才会有order_id值，其他计费方式order_id值为空。
    **取值范围**：
    不涉及。
  maintain_begin
    string    **参数解释**：
    维护时间窗开始时间，格式为HH:mm:ss。
    **取值范围**：
    不涉及。
  maintain_end
    string    **参数解释**：
    维护时间窗结束时间，格式为HH:mm:ss。
    **取值范围**：
    不涉及。
  enable_publicip
    boolean    **参数解释**：
    RabbitMQ实例是否开启公网访问功能。
    **取值范围**：
    - true：开启
    - false：未开启
  publicip_address
    string    **参数解释**：
    RabbitMQ实例绑定的弹性IP地址。
    
    如果未开启公网访问功能，该字段值为null。
    **取值范围**：
    不涉及。
  publicip_id
    string    **参数解释**：
    RabbitMQ实例绑定的弹性IP地址的ID。
    
    如果未开启公网访问功能，该字段值为null。
    **取值范围**：
    不涉及。
  management_connect_address
    string    **参数解释**：
    RabbitMQ实例的管理地址。
    **取值范围**：
    不涉及。
  management_connect_domain_name
    string    **参数解释**：
    RabbitMQ实例的管理域名。
    **取值范围**：
    不涉及。
  public_management_connect_address
    string    **参数解释**：
    RabbitMQ实例的公网管理地址。
    **取值范围**：
    不涉及。
  public_management_connect_domain_name
    string    **参数解释**：
    RabbitMQ实例的公网管理域名。
    **取值范围**：
    不涉及。
  ssl_enable
    boolean    **参数解释**：
    是否开启安全认证。
    **取值范围**：
    - true：开启
    - false：未开启
  enterprise_project_id
    string    **参数解释**：
    企业项目ID。
    **取值范围**：
    不涉及。
  is_logical_volume
    boolean    **参数解释**：
    实例扩容时用于区分老实例与新实例。
    **取值范围**：
    - true：新创建的实例，允许磁盘动态扩容不需要重启。
    - false：特别老的实例不支持磁盘扩容。
  extend_times
    integer    **参数解释**：
    实例扩容磁盘次数。
    **取值范围**：
    不涉及。
  type
    string    **参数解释**：
    实例类型。
    **取值范围**：
    - single：单机。
    - cluster：集群。
  product_id
    string    **参数解释**：
    产品标识。
    **取值范围**：
    不涉及。
  security_group_id
    string    **参数解释**：
    安全组ID。
    **取值范围**：
    不涉及。
  security_group_name
    string    **参数解释**：
    租户安全组名称。
    **取值范围**：
    不涉及。
  subnet_id
    string    **参数解释**：
    子网ID。
    **取值范围**：
    不涉及。
  available_zones.[N]
    array<string>    **参数解释**：
    可用区ID。
    **取值范围**：
    不涉及。
  available_zone_names.[N]
    array<string>    **参数解释**：
    可用区名称。。
    **取值范围**：
    不涉及。
  total_storage_space
    integer    **参数解释**：
    总共消息存储空间，单位：GB。
    **取值范围**：
    不涉及。
  storage_resource_id
    string    **参数解释**：
    存储资源ID。
    **取值范围**：
    不涉及。
  storage_spec_code
    string    **参数解释**：
    IO规格。
    **取值范围**：
    不涉及。
  ipv6_enable
    boolean    **参数解释**：
    是否开启IPv6。
    **取值范围**：
    - true：开启。
    - false：不开启。
  ipv6_connect_addresses.[N]
    array<string>    **参数解释**：
    IPv6的连接地址。
  tags.[N].key
    string    **参数解释**：
    标签键。
    **约束限制**：
    - 不能为空。
    
    - 对于同一个实例，Key值唯一。
    
    - 长度为1~128个字符（中文也可以输入128个字符）。
    
    - 由任意语种字母、数字、空格和字符组成，字符仅支持_ . : = + - @
    
    - 不能以_sys_开头。
    
    - 首尾字符不能为空格。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  tags.[N].value
    string    **参数解释**：
    标签值。
    **约束限制**：
    - 长度为0~255个字符（中文也可以输入255个字符）。
    
    - 由任意语种字母、数字、空格和字符组成，字符仅支持_ . : = + - @
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  service_type
    string    **参数解释**：
    服务类型。
    **取值范围**：
    advanced：服务类型。
  storage_type
    string    **参数解释**：
    存储类型。
    **取值范围**：
    hec：存储类型。
  disk_encrypted
    boolean    **参数解释**：
    是否开启磁盘加密。
    **取值范围**：
    - true：开启
    - false：不开启
  disk_encrypted_key
    string    **参数解释**：
    磁盘加密key，未开启磁盘加密时为空。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_user": "string",
  "available_zone_names": [
    "string"
  ],
  "available_zones": [
    "string"
  ],
  "broker_num": 1,
  "charging_mode": 0,
  "connect_address": "string",
  "connect_domain_name": "string",
  "created_at": "string",
  "description": "string",
  "disk_encrypted": true,
  "disk_encrypted_key": "string",
  "dns_enable": true,
  "enable_publicip": true,
  "engine": "string",
  "engine_version": "string",
  "enterprise_project_id": "string",
  "extend_times": 0,
  "instance_id": "string",
  "ipv6_connect_addresses": [
    "string"
  ],
  "ipv6_enable": true,
  "is_logical_volume": true,
  "maintain_begin": "string",
  "maintain_end": "string",
  "management_connect_address": "string",
  "management_connect_domain_name": "string",
  "name": "string",
  "order_id": "string",
  "port": 0,
  "product_id": "string",
  "public_connect_address": "string",
  "public_connect_domain_name": "string",
  "public_management_connect_address": "string",
  "public_management_connect_domain_name": "string",
  "publicip_address": "string",
  "publicip_id": "string",
  "resource_spec_code": "string",
  "security_group_id": "string",
  "security_group_name": "string",
  "service_type": "string",
  "specification": "string",
  "ssl_enable": true,
  "status": "string",
  "storage_resource_id": "string",
  "storage_space": 0,
  "storage_spec_code": "string",
  "storage_type": "string",
  "subnet_id": "string",
  "tags": [
    {
      "key": "string",
      "value": "string"
    }
  ],
  "total_storage_space": 0,
  "type": "single",
  "used_storage_space": 0,
  "user_id": "string",
  "user_name": "string",
  "vpc_id": "string",
  "vpc_name": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
