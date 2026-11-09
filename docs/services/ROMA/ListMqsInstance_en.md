# ListMqsInstance

This API is used to query a list of MQS instances.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/mqs/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --include_internal
    required    string    query    Whether internal instances are included. The value must be **true**.
```

## Examples

```bash
hcloud ROMA ListMqsInstance --cli-profile=profileName --project_id=value --include_internal=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_num
    integer    Number of instances.
  instances.[N].access_user
    string    Authentication username.
  instances.[N].agent_enable
    boolean    Whether to enable the proxy.
  instances.[N].available_zones.[N]
    array<string>    AZ ID.
  instances.[N].ces_version
    string    Cloud Eye version.
  instances.[N].charging_mode
    integer    Billing mode. The value **1** means pay-per-use, and **0** means yearly/monthly.
  instances.[N].connect_address
    string    IP address of an instance.
  instances.[N].connector_enable
    boolean    Whether dumping is enabled.
  instances.[N].connector_id
    string    Dump task ID.
  instances.[N].created_at
    string    Time when an instance was created.
    
     The time is a Unix timestamp, in millisecond.
  instances.[N].cross_vpc_info
    string    Cross-VPC access information.
  instances.[N].description
    string    Description.
  instances.[N].disk_encrypted
    boolean    Whether disk encryption is enabled.
  instances.[N].enable_auto_topic
    boolean    Whether automatic topic creation is enabled.
     - **true**: Automatic topic creation is enabled.
     - **false**: Automatic topic creation is disabled.
  instances.[N].enable_log_collection
    boolean    Whether log collection is enabled.
  instances.[N].enable_publicip
    boolean    Whether public access is enabled for an instance.
     - **true**: Public access is enabled.
     - **false**: Public access is disabled.
  instances.[N].engine
    string    Message engine.
  instances.[N].engine_version
    string    Version.
  instances.[N].enterprise_project_id
    string    Enterprise project ID.
  instances.[N].extend_times
    integer    Number of disk expansion times. If the value exceeds 20, no more disk cannot be added.
  instances.[N].instance_id
    string    Instance ID.
  instances.[N].ipv6_connect_addresses.[N]
    array<string>    IPv6 connection address.
  instances.[N].ipv6_enable
    boolean    Whether IPv6 is enabled.
  instances.[N].is_logical_volume
    boolean    Whether the instance is a new instance. This parameter is used to distinguish old instances from new instances during instance capacity expansion.
     - **true**: New instance, which allows dynamic disk capacity expansion without restarting the instance.
     - **false**: Old instance.
  instances.[N].kafka_manager_user
    string    Username for logging in to the Kafka Manager.
  instances.[N].kafka_private_connect_address
    string    Private connection address of the Kafka instance.
  instances.[N].kafka_public_status
    string    Whether public access is enabled for Kafka.
  instances.[N].listeners
    object    Listener information.
  instances.[N].maintain_begin
    string    Time at which the maintenance time window starts. The format is HH:mm:ss.
  instances.[N].maintain_end
    string    Time at which the maintenance time window ends. The format is HH:mm:ss.
  instances.[N].management_connect_address
    string    Connection address of the Kafka Manager of a Kafka instance.
  instances.[N].message_query_inst_enable
    boolean    Whether message query is enabled.
  instances.[N].mqs_connector_address
    string    MQS dump address.
  instances.[N].mqs_connector_enable
    boolean    Whether to enable the MQS dump function.
  instances.[N].name
    string    Instance name.
  instances.[N].node_num
    integer    Node quantity.
  instances.[N].order_id
    string    Order ID. This parameter has a value only when **charging_mode** is **0** (yearly/monthly).
  instances.[N].partition_num
    string    Maximum number of partitions. The maximum number of partitions of ROMA Connect instances varies with specifications.
  instances.[N].plugin_enable
    boolean    Whether to enable the plug-in function.
  instances.[N].pod_connect_address
    string    Connection address of the tenant side.
  instances.[N].port
    integer    Port of an instance.
  instances.[N].product_id
    string    Product ID.
  instances.[N].public_access_enabled
    string    Whether public network access is enabled. This API differs from the API indicating the time when public network access is enabled.
  instances.[N].public_bandwidth
    integer    Internet bandwidth.
  instances.[N].public_boundwidth
    integer    Public network access bandwidth.
  instances.[N].public_connect_address
    string    IP address of the instance for public access. This parameter is available only when public access is enabled for the instance.
  instances.[N].publicip_address
    string    Public network connection address.
  instances.[N].resource_spec_code
    string    Resource specification code.
     - **dms.instance.kafka.cluster.c3.mini**: Kafka instance, 100 MB/s reference bandwidth
     - **dms.instance.kafka.cluster.c3.small.2**: Kafka instance, 300 MB/s reference bandwidth
     - **dms.instance.kafka.cluster.c3.middle.2**: Kafka instance, 600 MB/s reference bandwidth
     - **dms.instance.kafka.cluster.c3.high.2**: Kafka instance, 1200 MB/s reference bandwidth
  instances.[N].rest_connect_address
    string    Connection address of the Kafka REST.
  instances.[N].rest_enable
    boolean    Whether Kafka REST is enabled.
  instances.[N].retention_policy
    string    Message retention policy.
  instances.[N].security_group_id
    string    Security group ID.
  instances.[N].security_group_name
    string    Security group name.
  instances.[N].service_type
    string    Service type.
  instances.[N].specification
    string    Instance specifications.
  instances.[N].ssl_enable
    boolean    Whether security authentication is enabled.
     - **true**: Security authentication is enabled.
     - **false**: Security authentication is disabled.
  instances.[N].status
    string    Instance status.
     - **CREATING**: The instance is being created.
     - **RUNNING**: The instance is running properly. Only instances in the **Running** state can provide services.
  instances.[N].storage_resource_id
    string    Storage resource ID.
  instances.[N].storage_space
    integer    Message storage space, in GB.
  instances.[N].storage_spec_code
    string    I/O specifications.
  instances.[N].storage_type
    string    Storage class.
  instances.[N].subnet_cidr
    string    Subnet segment.
  instances.[N].subnet_id
    string    Subnet ID.
  instances.[N].subnet_name
    string    Subnet name.
  instances.[N].support_features
    string    List of features supported by the Kafka instance.
  instances.[N].total_storage_space
    integer    Message storage space, in GB.
  instances.[N].trace_enable
    boolean    Whether message tracing is enabled.
  instances.[N].type
    string    Instance type. The value can be **cluster**.
  instances.[N].used_storage_space
    integer    Used message storage space, in GB.
  instances.[N].user_id
    string    User ID.
  instances.[N].user_name
    string    Username.
  instances.[N].vpc_client_plain
    boolean    Whether intra-VPC plaintext access is enabled.
  instances.[N].vpc_id
    string    VPC ID.
  instances.[N].vpc_name
    string    VPC name.
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
