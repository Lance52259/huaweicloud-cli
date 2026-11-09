# UpdateInstanceV2

更新专享版实例

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --description
    optional    string    body    实例描述。支持除>和<以外的字符，长度为0~255。
  --instance_name
    optional    string    body    实例名称。
    
    中英文字符开头，只能由中英文字符、数字、中划线、下划线组成，长度为3~64。
    
    > 中文字符必须为UTF-8或者unicode编码。
  --maintain_begin
    optional    string    body    维护时间窗开始时间。时间格式为 xx:00:00，xx取值为02,06,10,14,18,22。
    
    在这个时间段内，运维人员可以对该实例的节点进行维护操作。维护期间，业务可以正常使用，可能会发生闪断。维护操作通常几个月一次。
  --maintain_end
    optional    string    body    维护时间窗结束时间。时间格式为 xx:00:00，与维护时间窗开始时间相差4个小时。
    
    在这个时间段内，运维人员可以对该实例的节点进行维护操作。维护期间，业务可以正常使用，可能会发生闪断。维护操作通常几个月一次。
  --security_group_id
    optional    string    body    指定实例所属的安全组。
    
    获取方法如下：
    - 方法1：在虚拟私有云服务的控制台界面，进入安全组的详情页面查找安全组ID。
    - 方法2：通过虚拟私有云服务的API接口查询，具体方法请参见《虚拟私有云服务API参考》的“查询安全组列表”章节。
  --vpcep_service_name
    optional    string    body    终端节点服务的名称。
    
    支持英文、数字、中划线、下划线，0~16个字符。
    
    如果您填写该参数为空，系统生成的终端节点服务的名称为{region}.{service_id}。
    如果您填写该参数，系统生成的终端节点服务的名称为{region}.{vpcep_service_name}.{service_id}。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG UpdateInstanceV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG UpdateInstanceV2/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "instance_name": "string",
    "maintain_begin": "string",
    "maintain_end": "string",
    "security_group_id": "4b95a790-5cfc-463d-8de5-42199e55371c",
    "vpcep_service_name": "apig_vpcep1"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG UpdateInstanceV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
  "bandwidth_size": 5,
  "description": "test create instance",
  "enable_fullstack_ipv6": true,
  "enterprise_project_id": "0",
  "instance_name": "apig-demo",
  "maintain_begin": "22:00:00",
  "maintain_end": "02:00:00",
  "security_group_id": "36d0ec18-bd10-4da7-86f3-ad7a5ddc55d7",
  "spec": "PROFESSIONAL",
  "subnet_id": "a938121c-11c4-4c91-b983-bc9acd347bb5",
  "unreliable_ips": [
    "192.xx.xxx.xxx"
  ],
  "vpc_id": "0957108c-257c-4ce0-9e93-527d279ce763"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIC.7211",
  "error_msg": "Parameter value does not match the rules, parameter name[maintainBegin]"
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
