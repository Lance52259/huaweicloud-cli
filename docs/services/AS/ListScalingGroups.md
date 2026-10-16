# ListScalingGroups

根据输入条件过滤查询弹性伸缩组列表。查询结果分页显示。可根据伸缩组名称，伸缩配置ID，伸缩组状态，企业项目ID，起始行号，记录条数进行条件过滤查询。若不加过滤条件默认最多查询租户下20条伸缩组信息。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`GET /autoscaling-api/v1/{{project_id}}/scaling_group`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    企业项目ID，当传入all_granted_eps时表示查询该用户所有授权的企业项目下的伸缩组列表，如何获取企业项目ID，请参考[查询企业项目列表](https://support.huaweicloud.com/api-em/zh-cn_topic_0121230880.html)。说明：华为云帐号和拥有全局权限的IAM用户可以查询该用户所有伸缩组列表。授予部分企业项目的IAM用户，如果拥有超过100个企业项目，则只能返回有权限的前100个企业项目对应的伸缩组列表。
  --limit
    optional    integer    query    查询的记录条数，默认为20。取值范围为：0~100。
  --scaling_configuration_id
    optional    string    query    伸缩配置ID，通过查询弹性伸缩配置列表接口获取，详见[查询弹性伸缩配置列表](https://support.huaweicloud.com/api-as/as_06_0202.html)。
  --scaling_group_name
    optional    string    query    伸缩组名称
  --scaling_group_status
    optional    string    query    伸缩组状态，取值如下：
    
    - INSERVICE：正常状态
    - PAUSED：停用状态
    - ERROR：异常状态
    - DELETING：删除中
    - FREEZED：已冻结
  --start_number
    optional    integer    query    查询的起始行号，默认为0。最小值为0，最大值没有限制。
```

## 请求示例

1. 执行 `hcloud AS ListScalingGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS ListScalingGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "scaling_configuration_id": "value",
    "scaling_group_name": "value",
    "scaling_group_status": "value",
    "start_number": 1
  }
}
```

```bash
hcloud AS ListScalingGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_number
    integer    总记录数
  start_number
    integer    查询的开始记录号
  limit
    integer    查询记录数
  scaling_groups.[N].scaling_group_name
    string    伸缩组名称。
  scaling_groups.[N].scaling_group_id
    string    伸缩组ID。
  scaling_groups.[N].scaling_group_status
    string    伸缩组状态。
  scaling_groups.[N].scaling_configuration_id
    string    伸缩配置ID。
  scaling_groups.[N].scaling_configuration_name
    string    伸缩配置名称。
  scaling_groups.[N].current_instance_number
    integer    伸缩组中当前实例数。
  scaling_groups.[N].desire_instance_number
    integer    伸缩组期望实例数。
  scaling_groups.[N].min_instance_number
    integer    伸缩组最小实例数。
  scaling_groups.[N].max_instance_number
    integer    伸缩组最大实例数
  scaling_groups.[N].cool_down_time
    integer    冷却时间，单位是秒。
  scaling_groups.[N].lb_listener_id
    string    经典型负载均衡监听器ID，多个负载均衡监听器ID以逗号分隔。
  scaling_groups.[N].lbaas_listeners.[N].listener_id
    string    监听器ID
  scaling_groups.[N].lbaas_listeners.[N].pool_id
    string    后端云服务器组ID
  scaling_groups.[N].lbaas_listeners.[N].protocol_port
    integer    后端协议号，指后端云服务器监听的端口，取值范围[1,65535]
  scaling_groups.[N].lbaas_listeners.[N].weight
    integer    权重，指后端云服务器经分发得到的请求数量比例，取值范围[0,1]，默认为1。
  scaling_groups.[N].lbaas_listeners.[N].protocol_version
    string    指定ip协议版本
  scaling_groups.[N].available_zones.[N]
    array<string>    可用分区信息
  scaling_groups.[N].networks.[N].id
    string    网络ID
  scaling_groups.[N].networks.[N].ipv6_enable
    boolean    是否启用IPv6。取值为true时，标识此网卡已启用IPv6。
  scaling_groups.[N].networks.[N].ipv6_bandwidth.id
    string    IPv6共享带宽的ID。
  scaling_groups.[N].networks.[N].allowed_address_pairs.[N].ip_address
    string    是否开启源/目的检查开关。
    
    默认是开启，不允许置空。
    
    关闭：1.1.1.1/0
    开启：除“1.1.1.1/0”以外的其余值均按开启处理
  scaling_groups.[N].security_groups.[N].id
    string    安全组ID
  scaling_groups.[N].create_time
    string    创建伸缩组时间，遵循UTC时间。
  scaling_groups.[N].vpc_id
    string    伸缩组所在的VPC ID。
  scaling_groups.[N].detail
    string    伸缩组详情。
  scaling_groups.[N].is_scaling
    boolean    伸缩组伸缩标志。
  scaling_groups.[N].health_periodic_audit_method
    string    健康检查方式。
  scaling_groups.[N].health_periodic_audit_time
    integer    健康检查的间隔时间。
  scaling_groups.[N].health_periodic_audit_grace_period
    integer    健康状况检查宽限期。
  scaling_groups.[N].instance_terminate_policy
    string    移除策略。
  scaling_groups.[N].notifications.[N]
    array<string>    通知方式：EMAIL为发送邮件通知。该通知方式已经被废除，建议给弹性伸缩组配置通知功能。请参考[通知](https://support.huaweicloud.com/api-as/as_06_0800.html)。
  scaling_groups.[N].delete_publicip
    boolean    删除云服务器是否删除云服务器绑定的弹性IP。
  scaling_groups.[N].delete_volume
    boolean    删除云服务器是否删除云服务器绑定的数据盘
  scaling_groups.[N].cloud_location_id
    string    该参数为预留字段
  scaling_groups.[N].enterprise_project_id
    string    企业项目ID
  scaling_groups.[N].activity_type
    string    伸缩组活动类型
  scaling_groups.[N].multi_az_priority_policy
    string    伸缩组扩缩容时目标AZ选择的优先级策略
  scaling_groups.[N].iam_agency_name
    string    委托的名称委托是由租户管理员在统一身份认证服务（Identity and Access Management，IAM）上创建的，可以为弹性云服务器提供访问云服务的临时凭证。
  scaling_groups.[N].description
    string    伸缩组描述信息
  scaling_groups.[N].tags.[N].key
    string    资源标签键。最大长度36个unicode字符。key不能为空。（搜索时不对此参数做校验）。最多为10个，不能为空或者空字符串。且不能重复。
  scaling_groups.[N].tags.[N].value
    string    资源标签值列表，每个值最大长度43个unicode字符，每个key下最多为10个，同一个key中values不能重复。
    
    “*”为系统保留字符，如果value是以“*”开头表示按照“*”后面的值全模糊匹配。不能只传入“*”。
    如果values为空列表但不可缺省，则表示any_value（查询任意value）。value之间为或的关系。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit": 10,
  "scaling_groups": [
    {
      "available_zones": [
        "XXXA",
        "XXXB"
      ],
      "cool_down_time": 300,
      "create_time": "2021-04-14T03:09:18Z",
      "current_instance_number": 0,
      "delete_publicip": true,
      "delete_volume": true,
      "desire_instance_number": 0,
      "enterprise_project_id": "0",
      "health_periodic_audit_grace_period": 600,
      "health_periodic_audit_method": "NOVA_AUDIT",
      "health_periodic_audit_time": 5,
      "instance_terminate_policy": "OLD_CONFIG_OLD_INSTANCE",
      "is_scaling": false,
      "lbaas_listeners": [],
      "max_instance_number": 1,
      "min_instance_number": 0,
      "multi_az_priority_policy": "EQUILIBRIUM_DISTRIBUTE",
      "networks": [
        {
          "allowed_address_pairs": [],
          "id": "c1a2fdf3-7d65-46bd-a967-039cdea0abd2",
          "ipv6_enable": false
        }
      ],
      "scaling_configuration_id": "57da4923-6067-4952-bedd-f70744332be8",
      "scaling_configuration_name": "as-config-3565",
      "scaling_group_id": "7d03f471-779e-46b7-a4cd-9601e639e08a",
      "scaling_group_name": "as-group-dd48",
      "scaling_group_status": "INSERVICE",
      "security_groups": [],
      "tags": null,
      "vpc_id": "0f9c6ff3-84b9-4f65-be8a-00d6f22572d1"
    }
  ],
  "start_number": 0,
  "total_number": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
