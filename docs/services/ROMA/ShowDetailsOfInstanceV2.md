# ShowDetailsOfInstanceV2

查看实例详情

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apic/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
```

## 请求示例

```bash
hcloud ROMA ShowDetailsOfInstanceV2 --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    实例编号
  project_id
    string    实例所属项目编号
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
  type
    string    实例类型
    
    暂不支持
  spec
    string    实例规格：
    
    [- ROMA_BASIC：基础版实例](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)
    
    [- ROMA_PROFESSIONAL：专业版实例](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)
    
    [- ROMA_ENTERPRISE：企业版实例](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)
    
    [- ROMA_PLATINUM：铂金版实例](tag:hws,hws_hk,hcs,hcs_sm,fcs,g42)
    
    [- ROMA_BASIC_IPV6：基础版IPv6实例](tag:hcs,hcs_sm)
    
    [- ROMA_PROFESSIONAL_IPV6：专业版IPv6实例](tag:hcs,hcs_sm)
    
    [- ROMA_ENTERPRISE_IPV6：企业版IPv6实例](tag:hcs,hcs_sm)
    
    [- ROMA_PLATINUM_IPV6：铂金版IPv6实例](tag:hcs,hcs_sm)
    
    [ROMASITE_BASIC：Site版实例](tag:Site)
  create_time
    integer    实例创建时间。unix时间戳格式。
  enterprise_project_id
    string    企业项目ID，企业帐号必填
  eip_address
    string    实例绑定的弹性IP地址
  charging_mode
    integer    实例计费方式[，暂未使用](tag:fcs,hcs,hcs_sm,Site)
    [0：按需计费](tag:hws,hws_hk,g42)
    [1：包周期计费](tag:hws,hws_hk)
  cbc_metadata
    string    计费订单编号，[包周期计费时使用。](tag:hws,hws_hk)[暂未使用。](tag:fcs,hcs,hcs_sm,g42,Site)
  description
    string    实例描述
  vpc_id
    string    虚拟私有云ID。
  subnet_id
    string    子网的网络ID。
  security_group_id
    string    实例所属的安全组。
  maintain_begin
    string    '维护时间窗开始时间。时间格式为 xx:00:00，xx取值为02,06,10,14,18,22。'
    
    '在这个时间段内，运维人员可以对该实例的节点进行维护操作。维护期间，业务可以正常使用，可能会发生闪断。维护操作通常几个月一次。'
  maintain_end
    string    '维护时间窗结束时间。时间格式为 xx:00:00，与维护时间窗开始时间相差4个小时。'
    
    '在这个时间段内，运维人员可以对该实例的节点进行维护操作。维护期间，业务可以正常使用，可能会发生闪断。维护操作通常几个月一次'。
  ingress_ip
    string    实例入口，虚拟私有云访问地址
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
  listeners.[N].name
    string    监听器名称
  listeners.[N].port
    integer    监听器对外提供服务端口
  listeners.[N].backend.ip.[N]
    array<string>    后端主机地址列表
  listeners.[N].backend.port
    integer    后端服务端口，不存在时使用监听器端口
  listeners.[N].backend.health_check.protocol
    string    当前LVS只支持TCP_CHECK
  listeners.[N].backend.health_check.port
    integer    健康检查端口
  listeners.[N].backend.health_check.unhealthy
    integer    判定后端不健康的阈值，连续探测失败次数
  listeners.[N].backend.health_check.timeout
    integer    探测后端的超时时间，单位秒
  listeners.[N].backend.health_check.interval
    integer    探测后端的间隔时间，单位秒
  listeners.[N].ip_version
    integer    创建负载均衡器的IP协议类型
  supported_features.[N]
    array<string>    实例支持的特性列表
  ingress_ip_v6
    string    实例入口（IPv6）
    
    当前仅部分region部分可用区支持IPv6
  node_ips.livedata.[N]
    array<string>    自定义后端服务livedta组件节点ip列表
  node_ips.shubao.[N]
    array<string>    API网关shubao组件节点ip列表
  ingress_ips
    string    实例集群全量入口（多入口实例）
  cipher_type
    string    实例算法类型：
    - generalCipher：通用加密算法
    - SMCompatible：SM系列商密算法兼容
    - SMOnly：SM系列商密算法
    
    [暂不支持](tag:hws,hws_hk,g42,Site)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "available_zone_ids": "[region01, region02]",
  "bandwidth_size": 5,
  "description": "test create instance",
  "enterprise_project_id": "0",
  "instance_name": "apig-demo",
  "maintain_begin": "22:00:00",
  "maintain_end": "02:00:00",
  "security_group_id": "36d0ec18-bd10-4da7-86f3-ad7a5ddc55d7",
  "spec": "PROFESSIONAL",
  "subnet_id": "a938121c-11c4-4c91-b983-bc9acd347bb5",
  "vpc_id": "0957108c-257c-4ce0-9e93-527d279ce763"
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
