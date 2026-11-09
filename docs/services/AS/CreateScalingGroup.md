# CreateScalingGroup

伸缩组是具有相同应用场景的实例的集合，是启停伸缩策略和进行伸缩活动的基本单位。伸缩组内定义了最大实例数、期望实例数、最小实例数、虚拟私有云、子网、负载均衡等信息。默认最多可以创建10个伸缩组。如果伸缩组配置了负载均衡，在添加或移除实例时，会自动为实例绑定或解绑负载均衡监听器。如果伸缩组使用负载均衡健康检查方式，伸缩组中的实例需要启用负载均衡器的监听端口才能通过健康检查。端口启用可在安全组中进行配置，可参考添加安全组规则进行操作。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`POST /autoscaling-api/v1/{{project_id}}/scaling_group`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --networks.[N].id
    required    string    body    子网的网络id。
  --scaling_configuration_id
    required    string    body    伸缩配置ID，通过查询弹性伸缩配置列表接口获取。
  --scaling_group_name
    required    string    body    伸缩组名称(1-64个字符)，只能包含中文、字母、数字、下划线、中划线。
  --vpc_id
    required    string    body    VPC信息，通过查询VPC服务VPC列表接口获取，详见《虚拟私有云API参考》的“查询VPC列表”。
  --available_zones.[N]
    optional    array<string>    body    可用分区信息。弹性伸缩活动中自动添加的云服务器会被创建在指定的可用区中。如果没有指定可用分区，会由系统自动指定可用分区。详情请参考地区和终端节点。
  --cool_down_time
    optional    integer    body    冷却时间，取值范围0-86400，默认为300，单位是秒。 只针对告警策略生效，定时、周期策略和手动触发策略不受该参数限制。
  --delete_publicip
    optional    boolean    body    配置删除云服务器时是否删除云服务器绑定的弹性IP。取值为true或false，默认为false。true：删除云服务器时，会同时删除绑定在云服务器上的弹性IP。当弹性IP的计费方式为包年包月时，不会被删除。false：删除云服务器时，仅解绑定在云服务器上的弹性IP，不删除弹性IP。
  --delete_volume
    optional    boolean    body    配置删除云服务器时是否删除云服务器绑定的数据盘。取值为true或false，默认为false。 true：删除云服务器时，会同时删除绑定在云服务器上的数据盘。当数据盘的计费方式为包年包月时，不会被删除。 false：删除云服务器时，仅解绑定在云服务器上的数据盘，不删除数据盘。
  --description
    optional    string    body    伸缩组描述信息(0-256个字符)
  --desire_instance_number
    optional    integer    body    期望实例数量，默认值为最小实例数。最小实例数<=期望实例数<=最大实例数
  --enterprise_project_id
    optional    string    body    企业项目ID，用于指定伸缩组归属的企业项目。取值为0或无该值，表示属于default企业项目。取值为UUID，表示属于该UUID对应的企业项目，如何获取企业项目ID，请参考[查询企业项目列表](https://support.huaweicloud.com/api-em/zh-cn_topic_0121230880.html)。当伸缩组配置企业项目时，由该伸缩组创建的弹性云服务器将归属于该企业项目。否则将使用默认企业项目。说明：关于企业项目特性的详细信息，请参见[企业项目管理](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0131965280.html)。
  --health_periodic_audit_grace_period
    optional    integer    body    伸缩组实例健康状况检查宽限期，取值范围0-86400，单位是秒。当实例加入伸缩组并且进入已启用状态后，健康状况检查宽限期才会启动，伸缩组会等健康状况检查宽限期结束后才检查实例的运行状况。当伸缩组实例健康检查方式为ELB_AUDIT时，该参数生效，若不设置该参数，默认为600秒。
  --health_periodic_audit_method
    optional    string    body    伸缩组实例健康检查方式：ELB_AUDIT和NOVA_AUDIT。当伸缩组参数中设置负载均衡时，默认为ELB_AUDIT；否则默认为NOVA_AUDIT。ELB_AUDIT表示负载均衡健康检查方式，在有监听器的伸缩组中有效。NOVA_AUDIT表示弹性伸缩自带的健康检查方式。
  --health_periodic_audit_time
    optional    integer    body    伸缩组实例的健康检查周期，可设置为1、5、15、60、180（分钟），若不设置该参数，默认为5。若设置为0，可以实现10秒级健康检查。
  --iam_agency_name
    optional    string    body    委托的名称委托是由租户管理员在统一身份认证服务（Identity and Access Management，IAM）上创建的，可以为弹性云服务器提供访问云服务的临时凭证。
  --instance_terminate_policy
    optional    string    body    伸缩组实例移除策略：OLD_CONFIG_OLD_INSTANCE（默认）：从根据“较早创建的配置”创建的实例中筛选出较早创建的实例被优先移除。OLD_CONFIG_NEW_INSTANCE：从根据“较早创建的配置”创建的实例中筛选出较新创建的实例被优先移除。OLD_INSTANCE：较早创建的实例被优先移除。NEW_INSTANCE：较新创建的实例将被优先移除。
  --lb_listener_id
    optional    string    body    弹性负载均衡（经典型）监听器ID，最多支持绑定6个负载均衡监听器，多个负载均衡监听器ID以逗号分隔。首先使用vpc_id通过查询ELB服务负载均衡器列表接口获取负载均衡器的ID，详见《弹性负载均衡API参考》的“查询负载均衡器列表”，再使用该ID查询监听器列表获取，详见《弹性负载均衡API参考》的“查询监听器列表”。
  --lbaas_listeners.[N].pool_id
    optional    string    body    后端云服务器组ID
  --lbaas_listeners.[N].protocol_port
    optional    integer    body    后端协议号，指后端云服务器监听的端口，取值范围[1,65535]
  --lbaas_listeners.[N].protocol_version
    optional    string    body    指定ip协议版本
  --lbaas_listeners.[N].weight
    optional    integer    body    权重，指后端云服务器经分发得到的请求数量的比例，取值范围[0, 100]。
  --max_instance_number
    optional    integer    body    最大实例数量，默认值为0。
  --min_instance_number
    optional    integer    body    最小实例数量，默认值为0。
  --multi_az_priority_policy
    optional    string    body    伸缩组扩缩容时目标AZ选择的优先级策略：EQUILIBRIUM_DISTRIBUTE（默认）：均衡分布，云服务器扩缩容时优先保证available_zones列表中各AZ下虚拟机数量均衡，当无法在目标AZ下完成虚拟机扩容时，按照PICK_FIRST原则选择其他可用AZ。PICK_FIRST：选择优先，虚拟机扩缩容时目标AZ的选择按照available_zones列表的顺序进行优先级排序。
  --networks.[N].allowed_address_pairs.[N].ip_address
    optional    string    body    是否开启源/目的检查开关。
    
    默认是开启，不允许置空。
    
    关闭：1.1.1.1/0
    开启：除“1.1.1.1/0”以外的其余值均按开启处理
  --networks.[N].ipv6_bandwidth.id
    optional    string    body    IPv6共享带宽的ID。
  --networks.[N].ipv6_enable
    optional    boolean    body    是否启用IPv6。取值为true时，标识此网卡已启用IPv6。
  --notifications.[N]
    optional    array<string>    body    通知方式：EMAIL为发送邮件通知。该通知方式即将被废除，建议给弹性伸缩组配置通知功能。详见通知。
  --security_groups.[N].id
    optional    string    body    安全组ID。
  --tags.[N].key
    optional    string    body    资源标签键。最大长度36个unicode字符。key不能为空。（搜索时不对此参数做校验）。最多为10个，不能为空或者空字符串。且不能重复。
  --tags.[N].value
    optional    string    body    资源标签值列表，每个值最大长度43个unicode字符，每个key下最多为10个，同一个key中values不能重复。
    
    “*”为系统保留字符，如果value是以“*”开头表示按照“*”后面的值全模糊匹配。不能只传入“*”。
    如果values为空列表但不可缺省，则表示any_value（查询任意value）。value之间为或的关系。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AS CreateScalingGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS CreateScalingGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "available_zones": [
      {}
    ],
    "cool_down_time": 0,
    "delete_publicip": true,
    "delete_volume": true,
    "description": "string",
    "desire_instance_number": 0,
    "enterprise_project_id": "string",
    "health_periodic_audit_grace_period": 0,
    "health_periodic_audit_method": "ELB_AUDIT",
    "health_periodic_audit_time": 0,
    "iam_agency_name": "string",
    "instance_terminate_policy": "OLD_CONFIG_OLD_INSTANCE",
    "lb_listener_id": "string",
    "lbaas_listeners": [
      {
        "pool_id": "string",
        "protocol_port": 0,
        "protocol_version": "IPV4",
        "weight": 0
      }
    ],
    "max_instance_number": 0,
    "min_instance_number": 0,
    "multi_az_priority_policy": "EQUILIBRIUM_DISTRIBUTE",
    "networks": [
      {
        "allowed_address_pairs": [
          {
            "ip_address": "string"
          }
        ],
        "id": "3cd35bca-5a10-416f-8994-f79169559870",
        "ipv6_bandwidth": {
          "id": "string"
        },
        "ipv6_enable": true
      }
    ],
    "notifications": [
      {}
    ],
    "scaling_configuration_id": "string",
    "scaling_group_name": "string",
    "security_groups": [
      {
        "id": "23b7b999-0a30-4b48-ae8f-ee201a88a6ab"
      }
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AS CreateScalingGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  scaling_group_id
    string    伸缩组ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
