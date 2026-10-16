# ShowScalingGroup

查询一个指定弹性伸缩组详情。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`GET /autoscaling-api/v1/{{project_id}}/scaling_group/{{scaling_group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_group_id
    required    string    path    伸缩组ID。
```

## 请求示例

```bash
hcloud AS ShowScalingGroup --cli-profile=profileName --project_id=value --scaling_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  scaling_group.scaling_group_name
    string    伸缩组名称。
  scaling_group.scaling_group_id
    string    伸缩组ID。
  scaling_group.scaling_group_status
    string    伸缩组状态。
  scaling_group.scaling_configuration_id
    string    伸缩配置ID。
  scaling_group.scaling_configuration_name
    string    伸缩配置名称。
  scaling_group.current_instance_number
    integer    伸缩组中当前实例数。
  scaling_group.desire_instance_number
    integer    伸缩组期望实例数。
  scaling_group.min_instance_number
    integer    伸缩组最小实例数。
  scaling_group.max_instance_number
    integer    伸缩组最大实例数
  scaling_group.cool_down_time
    integer    冷却时间，单位是秒。
  scaling_group.lb_listener_id
    string    经典型负载均衡监听器ID，多个负载均衡监听器ID以逗号分隔。
  scaling_group.lbaas_listeners.[N].listener_id
    string    监听器ID
  scaling_group.lbaas_listeners.[N].pool_id
    string    后端云服务器组ID
  scaling_group.lbaas_listeners.[N].protocol_port
    integer    后端协议号，指后端云服务器监听的端口，取值范围[1,65535]
  scaling_group.lbaas_listeners.[N].weight
    integer    权重，指后端云服务器经分发得到的请求数量比例，取值范围[0,1]，默认为1。
  scaling_group.lbaas_listeners.[N].protocol_version
    string    指定ip协议版本
  scaling_group.available_zones.[N]
    array<string>    可用分区信息
  scaling_group.networks.[N].id
    string    网络ID
  scaling_group.networks.[N].ipv6_enable
    boolean    是否启用IPv6。取值为true时，标识此网卡已启用IPv6。
  scaling_group.networks.[N].ipv6_bandwidth.id
    string    IPv6共享带宽的ID。
  scaling_group.networks.[N].allowed_address_pairs.[N].ip_address
    string    是否开启源/目的检查开关。
    
    默认是开启，不允许置空。
    
    关闭：1.1.1.1/0
    开启：除“1.1.1.1/0”以外的其余值均按开启处理
  scaling_group.security_groups.[N].id
    string    安全组ID
  scaling_group.create_time
    string    创建伸缩组时间，遵循UTC时间。
  scaling_group.vpc_id
    string    伸缩组所在的VPC ID。
  scaling_group.detail
    string    伸缩组详情。
  scaling_group.is_scaling
    boolean    伸缩组伸缩标志。
  scaling_group.health_periodic_audit_method
    string    健康检查方式。
  scaling_group.health_periodic_audit_time
    integer    健康检查的间隔时间。
  scaling_group.health_periodic_audit_grace_period
    integer    健康状况检查宽限期。
  scaling_group.instance_terminate_policy
    string    移除策略。
  scaling_group.notifications.[N]
    array<string>    通知方式：EMAIL为发送邮件通知。该通知方式已经被废除，建议给弹性伸缩组配置通知功能。请参考[通知](https://support.huaweicloud.com/api-as/as_06_0800.html)。
  scaling_group.delete_publicip
    boolean    删除云服务器是否删除云服务器绑定的弹性IP。
  scaling_group.delete_volume
    boolean    删除云服务器是否删除云服务器绑定的数据盘
  scaling_group.cloud_location_id
    string    该参数为预留字段
  scaling_group.enterprise_project_id
    string    企业项目ID
  scaling_group.activity_type
    string    伸缩组活动类型
  scaling_group.multi_az_priority_policy
    string    伸缩组扩缩容时目标AZ选择的优先级策略
  scaling_group.iam_agency_name
    string    委托的名称委托是由租户管理员在统一身份认证服务（Identity and Access Management，IAM）上创建的，可以为弹性云服务器提供访问云服务的临时凭证。
  scaling_group.description
    string    伸缩组描述信息
  scaling_group.tags.[N].key
    string    资源标签键。最大长度36个unicode字符。key不能为空。（搜索时不对此参数做校验）。最多为10个，不能为空或者空字符串。且不能重复。
  scaling_group.tags.[N].value
    string    资源标签值列表，每个值最大长度43个unicode字符，每个key下最多为10个，同一个key中values不能重复。
    
    “*”为系统保留字符，如果value是以“*”开头表示按照“*”后面的值全模糊匹配。不能只传入“*”。
    如果values为空列表但不可缺省，则表示any_value（查询任意value）。value之间为或的关系。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "scaling_group": {
    "avaiable_zones": [
      "XXXA",
      "XXXB"
    ],
    "cool_down_time": 300,
    "create_time": "2018-07-23T02:46:29Z",
    "current_instance_number": 0,
    "delete_publicip": false,
    "desire_instance_number": 1,
    "enterprise_project_id": "c92b1a5d-6f20-43f2-b1b7-7ce35e58e413",
    "health_periodic_audit_grace_period": 600,
    "health_periodic_audit_method": "ELB_AUDIT",
    "health_periodic_audit_time": 5,
    "instance_terminate_policy": "OLD_CONFIG_OLD_INSTANCE",
    "is_scaling": false,
    "max_instance_number": 500,
    "min_instance_number": 0,
    "multi_az_priority_policy": "PICK_FIRST",
    "networks": [
      {
        "allowed_address_pairs": [],
        "id": "a8327883-6b07-4497-9c61-68d03ee193a",
        "ipv6_bandwidth": {
          "id": "076ee2ff-f23e-4338-b8ac-1bc7278532d5"
        },
        "ipv6_enable": true
      }
    ],
    "scaling_configuration_id": "1d281494-6085-4579-b817-c1f813be835f",
    "scaling_configuration_name": "as-config-test",
    "scaling_group_id": "77a7a397-7d2f-4e79-9da9-6a35e2709150",
    "scaling_group_name": "as-group-test",
    "scaling_group_status": "INSERVICE",
    "security_groups": [
      {
        "id": "8a4b1d5b-0054-419f-84b1-5c8a59ebc829"
      }
    ],
    "tags": null,
    "vpc_id": "863ccae2-ee85-4d27-bc5b-3ba2a198a9e2"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
