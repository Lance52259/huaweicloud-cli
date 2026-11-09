# ShowMqsInstance

This API is used to query details of an MQS instance.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/mqs/instances/{{instance_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud ROMA ShowMqsInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  access_user
    string    Authentication username.
  agent_enable
    boolean    Whether to enable the proxy.
  available_zones.[N]
    array<string>    AZ ID.
  ces_version
    string    Cloud Eye version.
  charging_mode
    integer    Billing mode. The value **1** means pay-per-use, and **0** means yearly/monthly.
  connect_address
    string    IP address of an instance.
  connector_enable
    boolean    Whether dumping is enabled.
  connector_id
    string    Dump task ID.
  created_at
    string    Time when an instance was created.
    
     The time is a Unix timestamp, in millisecond.
  cross_vpc_info
    string    Cross-VPC access information.
  description
    string    Description.
  disk_encrypted
    boolean    Whether disk encryption is enabled.
  enable_auto_topic
    boolean    Whether automatic topic creation is enabled.
     - **true**: Automatic topic creation is enabled.
     - **false**: Automatic topic creation is disabled.
  enable_log_collection
    boolean    Whether log collection is enabled.
  enable_publicip
    boolean    Whether public access is enabled for an instance.
     - **true**: Public access is enabled.
     - **false**: Public access is disabled.
  engine
    string    Message engine.
  engine_version
    string    Version.
  enterprise_project_id
    string    Enterprise project ID.
  extend_times
    integer    Number of disk expansion times. If the value exceeds 20, no more disk cannot be added.
  instance_id
    string    Instance ID.
  ipv6_connect_addresses.[N]
    array<string>    IPv6 connection address.
  ipv6_enable
    boolean    Whether IPv6 is enabled.
  is_logical_volume
    boolean    Whether the instance is a new instance. This parameter is used to distinguish old instances from new instances during instance capacity expansion.
     - **true**: New instance, which allows dynamic disk capacity expansion without restarting the instance.
     - **false**: Old instance.
  kafka_manager_user
    string    Username for logging in to the Kafka Manager.
  kafka_private_connect_address
    string    Private connection address of the Kafka instance.
  kafka_public_status
    string    Whether public access is enabled for Kafka.
  listeners
    object    Listener information.
  maintain_begin
    string    Time at which the maintenance time window starts. The format is HH:mm:ss.
  maintain_end
    string    Time at which the maintenance time window ends. The format is HH:mm:ss.
  management_connect_address
    string    Connection address of the Kafka Manager of a Kafka instance.
  message_query_inst_enable
    boolean    Whether message query is enabled.
  mqs_connector_address
    string    MQS dump address.
  mqs_connector_enable
    boolean    Whether to enable the MQS dump function.
  name
    string    Instance name.
  node_num
    integer    Node quantity.
  order_id
    string    Order ID. This parameter has a value only when **charging_mode** is **0** (yearly/monthly).
  partition_num
    string    Maximum number of partitions. The maximum number of partitions of ROMA Connect instances varies with specifications.
  plugin_enable
    boolean    Whether to enable the plug-in function.
  pod_connect_address
    string    Connection address of the tenant side.
  port
    integer    Port of an instance.
  product_id
    string    Product ID.
  public_access_enabled
    string    Whether public network access is enabled. This API differs from the API indicating the time when public network access is enabled.
  public_bandwidth
    integer    Internet bandwidth.
  public_boundwidth
    integer    Public network access bandwidth.
  public_connect_address
    string    IP address of the instance for public access. This parameter is available only when public access is enabled for the instance.
  publicip_address
    string    Public network connection address.
  resource_spec_code
    string    Resource specification code.
     - **dms.instance.kafka.cluster.c3.mini**: Kafka instance, 100 MB/s reference bandwidth
     - **dms.instance.kafka.cluster.c3.small.2**: Kafka instance, 300 MB/s reference bandwidth
     - **dms.instance.kafka.cluster.c3.middle.2**: Kafka instance, 600 MB/s reference bandwidth
     - **dms.instance.kafka.cluster.c3.high.2**: Kafka instance, 1200 MB/s reference bandwidth
  rest_connect_address
    string    Connection address of the Kafka REST.
  rest_enable
    boolean    Whether Kafka REST is enabled.
  retention_policy
    string    Message retention policy.
  security_group_id
    string    Security group ID.
  security_group_name
    string    Security group name.
  service_type
    string    Service type.
  specification
    string    Instance specifications.
  ssl_enable
    boolean    Whether security authentication is enabled.
     - **true**: Security authentication is enabled.
     - **false**: Security authentication is disabled.
  status
    string    Instance status.
     - **CREATING**: The instance is being created.
     - **RUNNING**: The instance is running properly. Only instances in the **Running** state can provide services.
  storage_resource_id
    string    Storage resource ID.
  storage_space
    integer    Message storage space, in GB.
  storage_spec_code
    string    I/O specifications.
  storage_type
    string    Storage class.
  subnet_cidr
    string    Subnet segment.
  subnet_id
    string    Subnet ID.
  subnet_name
    string    Subnet name.
  support_features
    string    List of features supported by the Kafka instance.
  total_storage_space
    integer    Message storage space, in GB.
  trace_enable
    boolean    Whether message tracing is enabled.
  type
    string    Instance type. The value can be **cluster**.
  used_storage_space
    integer    Used message storage space, in GB.
  user_id
    string    User ID.
  user_name
    string    Username.
  vpc_client_plain
    boolean    Whether intra-VPC plaintext access is enabled.
  vpc_id
    string    VPC ID.
  vpc_name
    string    VPC name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
  "enable_publicip": true,
  "engine": "kafka",
  "engine_version": "1.1.0",
  "extend_times": 0,
  "instance_id": "640bb069-151e-4d5e-bd1b-xxxxxxxxxxxx",
  "ipv6_connect_addresses": [],
  "ipv6_enable": false,
  "is_logical_volume": true,
  "kafka_private_connect_address": "192.168.0.227:9093,192.168.0.234:9093,192.168.0.57:9093",
  "kafka_public_status": "false",
  "listeners": [
    {
      "backend": {
        "health_check": {
          "param": null,
          "port": 9093,
          "protocol": "TCP_CHECK"
        },
        "ip": [
          "192.168.0.227"
        ],
        "port": 9096
      },
      "name": "mqs-kafka-1",
      "port": 9096
    },
    {
      "backend": {
        "health_check": {
          "param": null,
          "port": 9093,
          "protocol": "TCP_CHECK"
        },
        "ip": [
          "192.168.0.234"
        ],
        "port": 9097
      },
      "name": "mqs-kafka-2",
      "port": 9097
    },
    {
      "backend": {
        "health_check": {
          "param": null,
          "port": 20911,
          "protocol": "TCP_CHECK"
        },
        "ip": [
          "192.168.0.10"
        ],
        "port": 20911
      },
      "name": "mqs-connector-0",
      "port": 20911
    },
    {
      "backend": {
        "health_check": {
          "param": null,
          "port": 20912,
          "protocol": "TCP_CHECK"
        },
        "ip": [
          "192.168.0.17"
        ],
        "port": 20912
      },
      "name": "mqs-connector-1",
      "port": 20912
    },
    {
      "backend": {
        "health_check": {
          "param": null,
          "port": 9093,
          "protocol": "TCP_CHECK"
        },
        "ip": [
          "192.168.0.57"
        ],
        "port": 9095
      },
      "name": "mqs-kafka-0",
      "port": 9095
    },
    {
      "backend": {
        "health_check": {
          "param": null,
          "port": 9776,
          "protocol": "TCP_CHECK"
        },
        "ip": [
          "192.168.0.10",
          "192.168.0.17"
        ],
        "port": 9776
      },
      "name": "mqs-namesrv",
      "port": 9776
    },
    {
      "backend": {
        "health_check": {
          "param": null,
          "port": 9292,
          "protocol": "TCP_CHECK"
        },
        "ip": [
          "192.168.0.38",
          "192.168.0.230"
        ],
        "port": 9292
      },
      "name": "mqs-rest",
      "port": 9292
    }
  ],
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
  "publicip_address": "10.10.10.170",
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
  "subnet_cidr": "192.168.0.0/24",
  "subnet_id": "08c8e51c-7013-43ee-bb0a-xxxxxxxxxxxx",
  "subnet_name": "subnet-4afa",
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
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
