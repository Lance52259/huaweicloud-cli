# ShowDetailsOfInstanceV2

查询专享版实例详情

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
```

## 请求示例

```bash
hcloud APIG ShowDetailsOfInstanceV2/v2 --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    实例ID
  project_id
    string    实例所属租户ID
  instance_name
    string    实例名称
  status
    string    实例状态：
    - Creating：创建中
    - CreateSuccess：创建成功
    - CreateFail：创建失败
    - Initing：初始化中
    - Registering：注册中
    - Running：运行中
    - InitingFailed：初始化失败
    - RegisterFailed：注册失败
    - Installing：安装中
    - InstallFailed：安装失败
    - Updating：升级中
    - UpdateFailed：升级失败
    - Rollbacking：回滚中
    - RollbackSuccess：回滚成功
    - RollbackFailed：回滚失败
    - Deleting：删除中
    - DeleteFailed：删除失败
    - Unregistering：注销中
    - UnRegisterFailed：注销失败
    - CreateTimeout：创建超时
    - InitTimeout：初始化超时
    - RegisterTimeout：注册超时
    - InstallTimeout：安装超时
    - UpdateTimeout：升级超时
    - RollbackTimeout：回滚超时
    - DeleteTimeout：删除超时
    - UnregisterTimeout：注销超时
    - Starting：启动中
    - Freezing：冻结中
    - Frozen：已冻结
    - Restarting：重启中
    - RestartFail：重启失败
    - Unhealthy：实例异常
    - RestartTimeout：重启超时
    - Resizing：规格变更中
    - ResizeFailed：规格变更失败
    - ResizeTimeout：规格变更超时
  instance_status
    integer    实例状态对应编号
    - 1：创建中
    - 2：创建成功
    - 3：创建失败
    - 4：初始化中
    - 5：注册中
    - 6：运行中
    - 7：初始化失败
    - 8：注册失败
    - 10：安装中
    - 11：安装失败
    - 12：升级中
    - 13：升级失败
    - 20：回滚中
    - 21：回滚成功
    - 22：回滚失败
    - 23：删除中
    - 24：删除失败
    - 25：注销中
    - 26：注销失败
    - 27：创建超时
    - 28：初始化超时
    - 29：注册超时
    - 30：安装超时
    - 31：升级超时
    - 32：回滚超时
    - 33：删除超时
    - 34：注销超时
    - 35：启动中
    - 36：冻结中
    - 37：已冻结
    - 38：重启中
    - 39：重启失败
    - 40：实例异常
    - 41：重启超时
    - 42：规格变更中
    - 43：规格变更失败
    - 44：规格变更超时
  type
    string    实例类型
    
    默认apig
  spec
    string    实例规格：
    - BASIC：基础版实例
    - PROFESSIONAL：专业版实例
    - ENTERPRISE：企业版实例
    - PLATINUM：铂金版实例
    - BASIC_IPV6：基础版IPV6实例
    - PROFESSIONAL_IPV6：专业版IPV6实例
    - ENTERPRISE_IPV6：企业版IPV6实例
    - PLATINUM_IPV6：铂金版IPV6实例
  create_time
    integer    实例创建时间。unix时间戳格式。
  enterprise_project_id
    string    企业项目ID，企业账号必填
  eip_address
    string    实例绑定的弹性IP地址
  charging_mode
    integer    实例计费方式：
    - 0：按需计费
    - 1：[包周期计费](tag:hws,ctc)[暂未使用](tag:hws_hk,cmcc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,srg,ax)
  cbc_metadata
    string    [包周期计费订单编号](tag:hws,ctc)[计费订单编号参数暂未使用](tag:hws_hk,cmcc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,srg,ax)
  loadbalancer_provider
    string    实例使用的负载均衡器类型
    - lvs Linux虚拟服务器
    - elb 弹性负载均衡，elb仅部分region支持
  cbc_operation_locks.[N].lock_scene
    string    限制操作场景：
    - TO_PERIOD_LOCK：[按需转包周期场景锁，不允许进行删除、规格变更、按需转包周期等](tag:hws,ctc)[暂不支持](tag:hws_hk,cmcc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,srg,ax)
    - SPEC_CHG_LOCK：[包周期规格变更场景锁，不允许进行删除、规格变更等](tag:hws,ctc)[暂不支持](tag:hws_hk,cmcc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,srg,ax)
  cbc_operation_locks.[N].lock_source_id
    string    发起限制操作对象的标志
  description
    string    实例描述
  vpc_id
    string    虚拟私有云ID。
    
    获取方法如下：
      - 方法1：在虚拟私有云服务的控制台界面，进入虚拟私有云的详情页面查找VPC ID。
      - 方法2：通过虚拟私有云服务的API接口查询，具体方法请参见《虚拟私有云服务API参考》的“查询VPC列表”章节。
  subnet_id
    string    子网的网络ID。
    
    获取方法如下：
    - 方法1：在虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    - 方法2：通过虚拟私有云服务的API接口查询，具体方法请参见《虚拟私有云服务API参考》的“查询子网列表”章节。
  security_group_id
    string    指定实例所属的安全组。
    
    获取方法如下：
    - 方法1：在虚拟私有云服务的控制台界面，进入安全组的详情页面查找安全组ID。
    - 方法2：通过虚拟私有云服务的API接口查询，具体方法请参见《虚拟私有云服务API参考》的“查询安全组列表”章节。
  maintain_begin
    string    '维护时间窗开始时间。时间格式为 xx:00:00，xx取值为02,06,10,14,18,22。'
    
    '在这个时间段内，运维人员可以对该实例的节点进行维护操作。维护期间，业务可以正常使用，可能会发生闪断。维护操作通常几个月一次。'
  maintain_end
    string    '维护时间窗结束时间。时间格式为 xx:00:00，与维护时间窗开始时间相差4个小时。'
    
    '在这个时间段内，运维人员可以对该实例的节点进行维护操作。维护期间，业务可以正常使用，可能会发生闪断。维护操作通常几个月一次'。
  ingress_ip
    string    实例入口，虚拟私有云访问地址
  ingress_ip_v6
    string    实例入口，虚拟私有云访问地址 (IPv6)
  user_id
    string    实例所属用户ID
  nat_eip_ipv6_cidr
    string    出公网网段 (IPv6)  。
    
    当前仅部分region部分可用区支持IPv6
  eip_ipv6_address
    string    弹性IP地址(IPv6)。
    
    当前仅部分region部分可用区支持IPv6
  nat_eip_address
    string    实例出公网IP
  bandwidth_size
    integer    出公网带宽
  bandwidth_charging_mode
    string    出公网带宽计费模式
  available_zone_ids
    string    可用区
  instance_version
    string    实例版本编号
  virsubnet_id
    string    子网的网络ID。
    
    暂不支持
  roma_eip_address
    string    roma弹性公网IP。
    
    暂不支持
  listeners
    object    监听信息
    
    暂不支持
  supported_features.[N]
    array<string>    实例支持的特性列表
  endpoint_service.service_name
    string    终端节点服务名称
  endpoint_service.created_at
    string    创建时间
  endpoint_services.[N].service_name
    string    终端节点服务名称
  endpoint_services.[N].created_at
    string    创建时间
  node_ips.livedata.[N]
    array<string>    livedata节点IP地址列表
  node_ips.shubao.[N]
    array<string>    shubao节点IP地址列表
  node_ipv6_ips.livedata.[N]
    array<string>    livedata节点IP地址列表
  node_ipv6_ips.shubao.[N]
    array<string>    shubao节点IP地址列表
  public_ipv6_ips.[N]
    array<string>    实例IPV6出公网IP
  publicips.[N].ip_address
    string    IP地址
  publicips.[N].ipv6_address
    string    IPV6地址
  publicips.[N].bandwidth_size
    integer    带宽大小
  privateips.[N].ip_address
    string    IP地址
  privateips.[N].ipv6_address
    string    IPV6地址
  privateips.[N].bandwidth_size
    integer    带宽大小
  unreliable_ips.[N]
    array<string>    不建议使用的实例入口列表：分组子域名解析未指向到该列表的IP，不能用该列表的IP直接访问DEFAULT分组
  enable_fullstack_ipv6
    boolean    实例是否支持全量IPv6
    - true：支持，实例入口和实例出口都支持IPV6
    - false：不支持，仅实例入口支持IPV6
  is_releasable
    boolean    实例是否可释放
    - true：可释放
    - false：不可释放
  ingress_bandwidth_charging_mode
    string    入公网带宽计费模式
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "available_zone_ids": "[xx-xxx-7a, xx-xxx-7b]",
  "bandwidth_charging_mode": "bandwidth",
  "bandwidth_size": 5,
  "cbc_operation_locks": [
    {
      "lock_scene": "TO_PERIOD_LOCK",
      "lock_source_id": "CxxxxxxxxxxxM"
    }
  ],
  "charging_mode": 0,
  "create_time": 1635890506328,
  "description": "test create instance",
  "eip_address": null,
  "eip_ipv6_address": null,
  "enable_fullstack_ipv6": true,
  "endpoint_service": null,
  "endpoint_services": [
    {
      "created_at": "2021-8-03 06:04:43",
      "service_name": "xx-xxx-7a.apig.20bc4a91-1542-43s2-a278-b1e49c0hh6f9"
    }
  ],
  "enterprise_project_id": "0",
  "id": "8dfxxxxxxxxxxxxxxxxxxxxxxxxxx00p",
  "ingress_bandwidth_charging_mode": "bandwidth",
  "ingress_ip": "192.168.0.152",
  "ingress_ip_v6": null,
  "instance_name": "apig-demo",
  "instance_status": 6,
  "instance_version": "acc6d368a3cb4d47840380bf62b0ab32",
  "loadbalancer_provider": "elb",
  "maintain_begin": "22:00:00",
  "maintain_end": "02:00:00",
  "nat_eip_address": "xxx.xxx.xxx.xxx",
  "nat_eip_ipv6_cidr": null,
  "node_ips": {
    "livedata": [],
    "shubao": [
      "192.168.0.123",
      "192.168.0.114"
    ]
  },
  "node_ipv6_ips": {
    "livedata": [],
    "shubao": [
      "xxx:xxxx:xxxx:xxxx:xxxx:xxxx:xxxx:2b81",
      "xxx:xxxx:xxxx:xxxx:xxxx:xxxx:xxxx:2b84"
    ]
  },
  "privateips": [
    {
      "bandwidth_size": 5,
      "ip_address": "xxx.xxx.xxx.xxx",
      "ipv6_address": "xxx:xxxx:xxxx:xxxx:xxxx:xxxx:xxxx:2b8"
    }
  ],
  "project_id": "78xxxxxxxxxxxxxxxxxxxxxxxxxxxxoi",
  "public_ipv6_ips": [
    "xxx:xxxx:xxxx:xxxx:xxxx:xxxx:xxxx:2b83",
    "xxxx:xxxx:xxxx:xxxx:xxxx:xxxx:xxxx:6fee"
  ],
  "publicips": [
    {
      "bandwidth_size": 5,
      "ip_address": "xxx.xxx.xxx.xxx",
      "ipv6_address": "xxx:xxxx:xxxx:xxxx:xxxx:xxxx:xxxx:2b8"
    }
  ],
  "roma_eip_address": null,
  "security_group_id": "4b95a790-5cfc-463d-8de5-42199e55371c",
  "spec": "BASIC",
  "status": "Running",
  "subnet_id": "a3bd29e4-d5bc-414c-a79a-1f35ee4ead88",
  "supported_features": [
    "lts",
    "gateway_responses",
    "ratelimit",
    "request_body_size",
    "backend_timeout",
    "app_token",
    "app_basic",
    "app_secret",
    "multi_auth",
    "route",
    "sign_basic",
    "app_route",
    "backend_client_certificate",
    "ssl_ciphers",
    "cors",
    "app_quota",
    "app_acl",
    "real_ip_from_xff",
    "set_resp_headers",
    "vpc_backup",
    "throttle_strategy",
    "watch_instance",
    "sign_aes",
    "mock_status_code_and_header",
    "backend_retry_count",
    "custom_log",
    "real_ip_header_getter",
    "policy_sys_param",
    "vpc_name_modifiable",
    "breaker",
    "default_group_host_trustlist"
  ],
  "type": null,
  "unreliable_ips": [
    "192.xx.xxx.xxx"
  ],
  "user_id": "e966ff7227ef4df49df7d57aaf00f8ed",
  "virsubnet_id": "a3bd29e4-d5bc-414c-a79a-1f35ee4ead88",
  "vpc_id": "0402ea19-5457-4032-9d1b-eb48b98f6c66"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIC.7302",
  "error_msg": "Instance not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIC.9000",
  "error_msg": "Failed to request internal service"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
