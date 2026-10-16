# ListMqsInstance

查询MQS实例列表。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/mqs/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --include_internal
    required    string    query    是否包含内部的实例。include_internal参数必须为true。
```

## 请求示例

```bash
hcloud ROMA ListMqsInstance --cli-profile=profileName --project_id=value --include_internal=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].name
    string    实例名称。
  instances.[N].description
    string    描述信息。
  instances.[N].engine
    string    引擎。
  instances.[N].engine_version
    string    版本。
  instances.[N].specification
    string    实例规格。
  instances.[N].storage_space
    integer    消息存储空间，单位：GB。
  instances.[N].partition_num
    string    最大分区数。不同规格的ROMA Connect实例的最大分区数不相同。
  instances.[N].used_storage_space
    integer    已使用的消息存储空间，单位：GB。
  instances.[N].connect_address
    string    实例连接IP地址。
  instances.[N].port
    integer    实例连接端口。
  instances.[N].status
    string    实例的状态。
      - CREATING: 申请实例后，在实例状态进入运行中之前的状态。
      - RUNNING: 实例正常运行状态。在这个状态的实例可以运行您的业务。
  instances.[N].instance_id
    string    实例ID。
  instances.[N].resource_spec_code
    string    资源规格标识。
    
    - dms.instance.kafka.cluster.c3.mini：Kafka实例的基准带宽为100MByte/秒。
    
    - dms.instance.kafka.cluster.c3.small.2：Kafka实例的基准带宽为300MByte/秒。
    
    - dms.instance.kafka.cluster.c3.middle.2：Kafka实例的基准带宽为600MByte/秒。
    
    - dms.instance.kafka.cluster.c3.high.2：Kafka实例的基准带宽为1200MByte/秒。
  instances.[N].charging_mode
    integer    付费模式，1表示按需计费，0表示包周期计费。
  instances.[N].vpc_id
    string    VPC ID。
  instances.[N].vpc_name
    string    VPC的名称。
  instances.[N].created_at
    string    完成创建时间。
    
    格式为时间戳，指从格林威治时间 1970年01月01日00时00分00秒起至指定时间的偏差总毫秒数。
  instances.[N].user_id
    string    用户ID。
  instances.[N].user_name
    string    用户名。
  instances.[N].order_id
    string    订单ID，只有在包周期计费时才会有order_id值，其他计费方式order_id值为空。
  instances.[N].maintain_begin
    string    维护时间窗开始时间，格式为HH:mm:ss。
  instances.[N].maintain_end
    string    维护时间窗结束时间，格式为HH:mm:ss。
  instances.[N].enable_publicip
    boolean    实例是否开启公网访问功能。
    
    - true：开启
    
    - false：未开启
  instances.[N].management_connect_address
    string    Kafka实例的KafkaManager连接地址。
  instances.[N].ssl_enable
    boolean    是否开启安全认证。
    - true：开启
    - false：未开启
  instances.[N].enterprise_project_id
    string    企业项目ID。
  instances.[N].is_logical_volume
    boolean    实例扩容时用于区分老实例与新实例。
    
    - true：新创建的实例，允许磁盘动态扩容不需要重启。
    
    - false：老实例
  instances.[N].extend_times
    integer    实例扩容磁盘次数，如果超过20次则无法扩容磁盘。
  instances.[N].enable_auto_topic
    boolean    是否打开kafka自动创建topic功能。
    
    - true：开启
    
    - false：关闭
  instances.[N].type
    string    实例类型：集群，cluster。
  instances.[N].product_id
    string    产品标识。
  instances.[N].security_group_id
    string    安全组ID。
  instances.[N].security_group_name
    string    租户安全组名称。
  instances.[N].subnet_id
    string    子网ID。
  instances.[N].subnet_name
    string    子网名称。
  instances.[N].subnet_cidr
    string    子网网段。
  instances.[N].available_zones.[N]
    array<string>    可用区ID。
  instances.[N].total_storage_space
    integer    总共消息存储空间，单位：GB。
  instances.[N].public_connect_address
    string    实例公网连接IP地址。当实例开启了公网访问，实例才包含该参数。
  instances.[N].storage_resource_id
    string    存储资源ID。
  instances.[N].storage_spec_code
    string    IO规格。
  instances.[N].service_type
    string    服务类型。
  instances.[N].storage_type
    string    存储类型。
  instances.[N].retention_policy
    string    消息老化策略。
  instances.[N].kafka_public_status
    string    Kafka公网开启状态。
  instances.[N].public_bandwidth
    integer    公网带宽。
  instances.[N].kafka_manager_user
    string    登录Kafka Manager的用户名。
  instances.[N].enable_log_collection
    boolean    是否开启消息收集功能。
  instances.[N].cross_vpc_info
    string    跨VPC访问信息。
  instances.[N].ipv6_enable
    boolean    是否开启ipv6。
  instances.[N].ipv6_connect_addresses.[N]
    array<string>    IPv6的连接地址。
  instances.[N].connector_enable
    boolean    是否开启转储。
  instances.[N].connector_id
    string    转储任务ID。
  instances.[N].mqs_connector_enable
    boolean    是否开启MQS connector。
  instances.[N].mqs_connector_address
    string    MQS connector地址。
  instances.[N].plugin_enable
    boolean    是否开启插件功能。
  instances.[N].rest_enable
    boolean    是否开启Kafka rest功能。
  instances.[N].rest_connect_address
    string    Kafka rest地址。
  instances.[N].message_query_inst_enable
    boolean    是否开启消息查询功能。
  instances.[N].vpc_client_plain
    boolean    是否开启VPC明文访问。
  instances.[N].support_features
    string    Kafka实例支持的特性功能。
  instances.[N].trace_enable
    boolean    是否开启消息轨迹功能。
  instances.[N].pod_connect_address
    string    租户侧连接地址。
  instances.[N].disk_encrypted
    boolean    是否开启磁盘加密。
  instances.[N].kafka_private_connect_address
    string    Kafka实例私有连接地址。
  instances.[N].ces_version
    string    云监控版本。
  instances.[N].node_num
    integer    节点数量。
  instances.[N].publicip_address
    string    公网连接地址。
  instances.[N].listeners
    object    监听信息。
  instances.[N].public_access_enabled
    string    是否开启公网访问。用于区分何时开启的公网访问。
  instances.[N].public_boundwidth
    integer    公网访问带宽。
  instances.[N].access_user
    string    认证用户名。
  instances.[N].agent_enable
    boolean    是否开启代理。
  instance_num
    integer    实例数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_num": 2,
  "instances": [
    {
      "access_user": "mqs-gen-user-1601016526411",
      "agent_enable": false,
      "available_zones": [
        "9f1c5806706d4c1fb0eb72f0a9b18c77"
      ],
      "ces_version": "linux,v1,v2",
      "charging_mode": 1,
      "connect_address": "192.168.0.57,192.168.0.227,192.168.0.234",
      "connector_enable": false,
      "connector_id": "",
      "created_at": "1601016527494",
      "cross_vpc_info": "{\"192.168.0.227\":{\"advertised_ip\":\"192.168.0.227\",\"port\":9011,\"port_id\":\"6ba24c0a-c3ba-4fb8-9adb-84b7a346a623\"},\"192.168.0.57\":{\"advertised_ip\":\"192.168.0.57\",\"port\":9011,\"port_id\":\"4d34a44d-d968-4dcb-89a9-e38e62626df6\"},\"192.168.0.234\":{\"advertised_ip\":\"192.168.0.234\",\"port\":9011,\"port_id\":\"9eac2e81-323c-4d2d-acce-7f84f2d3bd9b\"}}",
      "description": "roma-mqs",
      "disk_encrypted": false,
      "enable_auto_topic": false,
      "enable_log_collection": false,
      "enable_publicip": false,
      "engine": "kafka",
      "engine_version": "1.1.0",
      "extend_times": 0,
      "instance_id": "640bb069-151e-4d5e-bd1b-xxxxxxxxxxxx",
      "ipv6_connect_addresses": [],
      "ipv6_enable": false,
      "is_logical_volume": true,
      "kafka_private_connect_address": "192.168.0.227:9093,192.168.0.234:9093,192.168.0.57:9093",
      "kafka_public_status": "false",
      "maintain_begin": "22:00:00",
      "maintain_end": "02:00:00",
      "message_query_inst_enable": true,
      "mqs_connector_address": "192.168.0.10:9776;192.168.0.17:9776",
      "mqs_connector_enable": true,
      "name": "romamqs_640bb069-151e-4d5e-bd1b-xxxxxxxxxxxx",
      "node_num": 3,
      "partition_num": "300",
      "plugin_enable": false,
      "pod_connect_address": "10.10.10.122:9080,10.10.10.96:9080,10.10.10.66:9080",
      "port": 9093,
      "product_id": "00300-30308-0--0",
      "public_access_enabled": "false",
      "public_bandwidth": 0,
      "public_boundwidth": 0,
      "resource_spec_code": "dms.instance.kafka.cluster.c3.mini",
      "rest_connect_address": "https://10.10.10.170:9292",
      "rest_enable": true,
      "retention_policy": "produce_reject",
      "security_group_id": "20d120f2-70ba-4c8d-a6a4-xxxxxxxxxxxx",
      "security_group_name": "sg-5ab2",
      "service_type": "advanced",
      "specification": "100MB",
      "ssl_enable": true,
      "status": "RUNNING",
      "storage_resource_id": "234705d3-8f33-451a-92aa-xxxxxxxxxxxx",
      "storage_space": 490,
      "storage_spec_code": "dms.physical.storage.normal",
      "storage_type": "hec",
      "subnet_id": "08c8e51c-7013-43ee-bb0a-xxxxxxxxxxxx",
      "support_features": "kafka.crossvpc.domain.enable,feature.physerver.kafka.topic.accesspolicy,rabbitmq.plugin.management,roma_app_enable,auto_topic_switch,feature.physerver.kafka.user.manager,route,kafka.new.pod.port,feature.physerver.kafka.topic.modify,message_trace_enable,features.pod.token.access,roma.user.manage.no.support,feature.physerver.kafka.pulbic.dynamic,features.log.collection",
      "total_storage_space": 600,
      "trace_enable": false,
      "type": "cluster",
      "used_storage_space": 25,
      "user_id": "4d1a542e7bcf400cb9c8efada01406d8",
      "user_name": "paas_test",
      "vpc_client_plain": false,
      "vpc_id": "5810f4bb-b202-45cd-a5d1-xxxxxxxxxxxx",
      "vpc_name": "vpc-4aeb"
    },
    {
      "access_user": "mqs-gen-user-1600075937011",
      "agent_enable": false,
      "available_zones": [
        "9f1c5806706d4c1fb0eb72f0a9b18c77"
      ],
      "ces_version": "linux,v1,v2",
      "charging_mode": 1,
      "connect_address": "192.168.0.25,192.168.0.92,192.168.0.220",
      "connector_enable": false,
      "connector_id": "",
      "created_at": "1600075938106",
      "cross_vpc_info": "{\"192.168.0.25\":{\"advertised_ip\":\"192.168.0.25\",\"port\":9011,\"port_id\":\"bcf9ba5e-26f4-4d09-b566-014eac1c804b\"},\"192.168.0.92\":{\"advertised_ip\":\"192.168.0.92\",\"port\":9011,\"port_id\":\"43bbffdd-07bf-450f-b1cd-c5e553c77c0f\"},\"192.168.0.220\":{\"advertised_ip\":\"192.168.0.220\",\"port\":9011,\"port_id\":\"dc26f9c0-2d2b-4522-9f22-b5b3d726121e\"}}",
      "description": "roma-mqs",
      "disk_encrypted": false,
      "enable_auto_topic": false,
      "enable_log_collection": false,
      "enable_publicip": false,
      "engine": "kafka",
      "engine_version": "1.1.0",
      "extend_times": 0,
      "instance_id": "54fc780d-bf6f-4402-8149-xxxxxxxxxxxx",
      "ipv6_connect_addresses": [],
      "ipv6_enable": false,
      "is_logical_volume": true,
      "kafka_private_connect_address": "192.168.0.25:9093,192.168.0.92:9093,192.168.0.220:9093",
      "kafka_public_status": "false",
      "maintain_begin": "22:00:00",
      "maintain_end": "02:00:00",
      "message_query_inst_enable": true,
      "mqs_connector_address": "192.168.0.66:9776;192.168.0.65:9776",
      "mqs_connector_enable": true,
      "name": "romamqs_54fc780d-bf6f-4402-8149-xxxxxxxxxxxx",
      "node_num": 3,
      "partition_num": "300",
      "plugin_enable": false,
      "pod_connect_address": "10.10.10.244:9080,10.10.10.79:9080,10.10.10.64:9080",
      "port": 9093,
      "product_id": "00300-30308-0--0",
      "public_access_enabled": "false",
      "public_bandwidth": 0,
      "public_boundwidth": 0,
      "resource_spec_code": "dms.instance.kafka.cluster.c3.mini",
      "rest_connect_address": "https://10.10.10.57:9292",
      "rest_enable": true,
      "retention_policy": "produce_reject",
      "security_group_id": "a9b9667f-8a48-4317-b637-xxxxxxxxxxxx",
      "security_group_name": "default",
      "service_type": "advanced",
      "specification": "100MB",
      "ssl_enable": true,
      "status": "RUNNING",
      "storage_resource_id": "0b391dcb-ccc8-4f9d-9440-xxxxxxxxxxxx",
      "storage_space": 492,
      "storage_spec_code": "dms.physical.storage.high",
      "storage_type": "hec",
      "subnet_id": "08c8e51c-7013-43ee-bb0a-xxxxxxxxxxxx",
      "support_features": "kafka.crossvpc.domain.enable,route,kafka.new.pod.port,feature.physerver.kafka.topic.modify,feature.physerver.kafka.topic.accesspolicy,message_trace_enable,features.pod.token.access,rabbitmq.plugin.management,roma_app_enable,features.log.collection,auto_topic_switch,feature.physerver.kafka.user.manager",
      "total_storage_space": 600,
      "trace_enable": false,
      "type": "cluster",
      "used_storage_space": 25,
      "user_id": "4d1a542e7bcf400cb9c8efada01406d8",
      "user_name": "paas_test",
      "vpc_client_plain": false,
      "vpc_id": "5810f4bb-b202-45cd-a5d1-xxxxxxxxxxxx",
      "vpc_name": "vpc-4aeb"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
