# ShowInstance

通过实例ID查询实例的详细信息。

- 云服务：DCS（DCS）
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
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud DCS ShowInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vpc_name
    string    VPC的名称。
  charging_mode
    integer    付费模式，0表示按需计费，1表示包年/包月计费。
  vpc_id
    string    VPC ID
  user_name
    string    用户名。
  created_at
    string    完成创建时间。格式为：2017-03-31T12:24:46.297Z
  description
    string    实例描述。
  security_group_id
    string    安全组ID。
  security_group_name
    string    租户安全组名称。
  max_memory
    integer    总内存，单位：MB。
  used_memory
    integer    已使用的内存，单位：MB。
  capacity
    integer    缓存实例的容量（G Byte）。
  capacity_minor
    string    单机小规格的缓存容量。
  maintain_begin
    string    维护时间窗开始时间，为UTC时间，格式为HH:mm:ss
  maintain_end
    string    维护时间窗结束时间，为UTC时间，格式为HH:mm:ss
  engine
    string    缓存实例的引擎类型。
  no_password_access
    string    是否允许免密码访问缓存实例。
    - true：该实例无需密码即可访问。
    - false：该实例必须通过密码认证才能访问。
  ip
    string    连接缓存实例的IP地址。如果是集群实例，返回多个IP地址，使用逗号分隔。如：192.168.0.1，192.168.0.2。
  instance_backup_policy.backup_policy_id
    string    备份策略ID
  instance_backup_policy.created_at
    string    创建时间。格式为：2022-04-11T09:45:24.790Z
  instance_backup_policy.updated_at
    string    更新时间。格式为：2022-04-12T02:22:03.269Z
  instance_backup_policy.policy.backup_type
    string    备份类型。
    - auto：自动备份
    - manual：手动备份
  instance_backup_policy.policy.save_days
    integer    当backup_type设置为auto时，该参数为必填。
    保留天数，单位：天，取值范围：1-7。
  instance_backup_policy.policy.periodical_backup_plan.timezone_offset
    string    备份的时区。取值为-1200 ~+1200之间的时区。若为空则默认使用DCS-Server节点的当前时区。
  instance_backup_policy.policy.periodical_backup_plan.backup_at.[N]
    array<integer>    每周的周几开始备份，取值1-7，1代表周一，7代表周日。
  instance_backup_policy.policy.periodical_backup_plan.period_type
    string    备份周期类型，目前支持“weekly”。
  instance_backup_policy.policy.periodical_backup_plan.begin_at
    string    备份执行时间，“00:00-01:00”代表0点开始执行备份。
  instance_backup_policy.tenant_id
    string    租户ID
  az_codes.[N]
    array<string>    实例所在的可用区。返回“可用区Code”
  available_zones.[N]
    array<string>    实例所在的可用区id。返回"可用区ID"
  access_user
    string    通过密码认证访问缓存实例的认证用户名。
  instance_id
    string    实例ID。
  port
    integer    缓存的端口。
  user_id
    string    用户id。
  name
    string    实例名称。
  spec_code
    string    产品规格编码
  subnet_id
    string    子网ID。
  subnet_name
    string    子网名称。
  subnet_cidr
    string    子网网段。
  engine_version
    string    缓存版本。
  order_id
    string    订单ID。
  status
    string    缓存实例的状态。详细状态说明见[缓存实例状态说明](https://support.huaweicloud.com/api-dcs/dcs-api-0312047.html)
  domain_name
    string    实例的域名。
  readonly_domain_name
    string    实例的只读域名，只有主备实例有该字段。
  enable_publicip
    boolean    Redis缓存实例是否开启公网访问功能。
    - true：开启
    - false：不开启
  publicip_id
    string    Redis缓存实例绑定的弹性IP地址的id。
    如果未开启公网访问功能，该字段值为null。
  publicip_address
    string    Redis缓存实例绑定的弹性IP地址。
    如果未开启公网访问功能，该字段值为null。
  enable_ssl
    boolean    Redis缓存实例开启公网访问功能时，是否选择支持ssl。
    - true：开启
    - false：不开启
  service_upgrade
    boolean    实例是否存在升级任务。
    - true：存在
    - false：不存在
  service_task_id
    string    升级任务的ID。
    - 当service_upgrade为true时，为升级任务的ID。
    - 当service_upgrade为false时，该参数为空。
  enterprise_project_id
    string    企业项目ID。
  backend_addrs
    string    集群实例的后端服务地址。
  features.support_acl
    boolean    是否支持acl
    - true：是
    - false：否
  features.support_transparent_client_ip
    boolean    实例是否支持客户端ip透传
    - true：是
    - false：否
  features.support_ssl
    boolean    是否支持SSL
    - true：是
    - false：否
  features.support_audit_log
    boolean    是否支持审计日志
    - true: 是
    - false: 否
  domain_name_info.support_public_resolve
    boolean    是否开启公网域名解析。
    - true：开启
    - false：未开启
  domain_name_info.is_latest_rules
    boolean    当前域名是否已为最新。
    - true：是
    - false：否
  domain_name_info.zone_name
    string    域名的区域后缀。
  domain_name_info.history_domain_names.[N].domain_name
    string    实例历史域名。
  domain_name_info.history_domain_names.[N].is_readonly
    boolean    是否只读域名
    - true：是
    - false：否
  transparent_client_ip_enable
    boolean    是否开启客户端ip透传。
  sub_status
    string    实例子状态。
  tags.[N].key
    string    标签键
    - 不能为空。
    - 对于同一资源键值唯一。
    - 长度不超过36个字符。
    - 标签的键必须唯一且输入不能为空。
  tags.[N].value
    string    标签值
    - action为create时必选。action为delete时非必选。
    - 长度不超过43个字符。
  cpu_type
    string    实例CPU类型，通常为x86_64或aarch64
  enterprise_project_name
    string    企业项目名称。
  update_at
    string    更新时间，形如2022-07-06T09:32:16.502Z
  product_type
    string    版本类型：社区版、企业版
  storage_type
    string    存储类型：内存存储
  launched_at
    string    启动时间，形如2022-07-06T09:32:16.502Z
  cache_mode
    string    缓存类型：单机类型，主备类型，主备读写分离，Proxy集群类型，原生集群类型
  support_slow_log_flag
    string    是否支持慢日志
  db_number
    integer    数据库数量
  replica_count
    integer    副本数
  sharding_count
    integer    集群实例分片个数
  bandwidth_info.begin_time
    integer    临时扩容开始时间
  bandwidth_info.end_time
    integer    临时扩容结束时间
  bandwidth_info.current_time
    integer    当前时间
  bandwidth_info.bandwidth
    integer    当前带宽，单位为GB
  bandwidth_info.next_expand_time
    integer    下一个扩容时间
  bandwidth_info.expand_count
    integer    扩容数量
  bandwidth_info.expand_effect_time
    integer    临时扩容时间间隔
  bandwidth_info.expand_interval_time
    integer    下一次可以扩容间隔时间
  bandwidth_info.max_expand_count
    integer    最大扩容数量
  bandwidth_info.task_running
    boolean    任务是否运行
  bandwidth_info.assured_bandwidth
    integer    **参数解释**：
    实例基准带宽。
    **取值范围**：
    不涉及。
  bandwidth_info.max_bandwidth_for_node
    integer    **参数解释**：
    节点最大带宽。
    **取值范围**：
    不涉及。
  cloud_service_type_code
    string    云服务类型编码。
  cloud_resource_type_code
    string    云资源类型编码。
  inquery_spec_code
    string    运营系统中的规格编码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_user": null,
  "available_zones": [
    "d539378ec1314c85b76fefa3f7071458"
  ],
  "az_codes": [
    "cn-north-4a"
  ],
  "capacity": 64,
  "capacity_minor": null,
  "charging_mode": 0,
  "cloud_resource_type_code": "hws.resource.type.dcs3",
  "cloud_service_type_code": "hws.service.type.dcs",
  "cpu_type": "x86_64",
  "created_at": "2018-12-11T07:24:18.149Z",
  "description": null,
  "domain_name": "redis-979e9a6-dcs-125d.dcs.huaweicloud.com",
  "domain_name_info": {
    "history_domain_names": [
      {
        "domain_name": "redis-5fd65919-8151-4910-8fd8-1c743248f0e2.dcs.com",
        "is_readonly": true
      }
    ],
    "is_latest_rules": true,
    "support_public_resolve": true,
    "zone_name": "dcs.com"
  },
  "enable_publicip": false,
  "enable_ssl": false,
  "engine": "Redis",
  "engine_version": "3.0.7",
  "enterprise_project_id": "0",
  "enterprise_project_name": "default",
  "features": {
    "support_acl": true,
    "support_audit_log": false,
    "support_ssl": true,
    "support_transparent_client_ip": true
  },
  "inquery_spec_code": "redis.ha.xu1.tiny.r2.128",
  "instance_backup_policy": null,
  "instance_id": "979e9a6b-e2f5-4b5d-8e98-fea495ea27a1",
  "ip": "192.168.1.48",
  "maintain_begin": "02:00:00",
  "maintain_end": "06:00:00",
  "max_memory": 65536,
  "name": "dcs-125d",
  "no_password_access": "true",
  "order_id": null,
  "port": 6379,
  "publicip_address": null,
  "publicip_id": null,
  "security_group_id": "ecefdad9-c8be-42aa-9d5d-9ab46a221240",
  "security_group_name": "sg--test-hanwang",
  "service_task_id": null,
  "service_upgrade": false,
  "spec_code": "dcs.cluster",
  "status": "RUNNING",
  "sub_status": "UPDATE_SSL",
  "subnet_cidr": "192.168.1.0/24",
  "subnet_id": "9b32218f-6389-485a-912e-076fe9df6fa7",
  "subnet_name": "subnet-7e46",
  "tags": [
    {
      "key": 1,
      "value": "DCS"
    }
  ],
  "transparent_client_ip_enable": true,
  "used_memory": 33,
  "user_id": "9bfac09d9bcd4eb7bb1465a7bcff815b",
  "user_name": "r00209145",
  "vpc_id": "d1e8008d-8182-4c86-a142-1ae9349bdc64",
  "vpc_name": "vpc-807d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
