# ListHostStatus

查询云服务器列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/host-management/hosts`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --above_version
    optional    boolean    query    **参数解释** :
    是否返回比当前版本高的所有版本
    **约束限制** :
    不涉及
    **取值范围** :
    true或者false
    **默认取值** :
    不涉及
  --agent_status
    optional    string    query    **参数解释**:
    Agent的状态
    **约束限制**:
    不涉及
    **取值范围**:
    Agent的状态分为两类：
    - installed：已安装。已安装状态包含以下四种情况：
      - online：在线。表示Agent已经成功安装并且与HSS云端防护中心保持连接。
      - offline：离线。表示虽然Agent已经安装，但当前与HSS云端防护中心的连接中断。
      - install_failed：安装失败。表示在尝试安装过程中遇到错误或问题，导致安装未能完成。
      - installing：安装中。表示当前正在进行Agent安装。
    - not_installed ：未安装。表示服务器中尚未安装Agent。
    如果您要筛选除在线以外所有状态的Agent，可设置not_online（仅作为查询条件）
    **默认取值**:
    不涉及
  --agent_upgradable
    optional    boolean    query    **参数解释** :
    agent是否可升级
    **约束限制** :
    不涉及
    **取值范围** :
    true或者false
    **默认取值** :
    不涉及
  --asset_value
    optional    string    query    **参数解释** :
    资产重要性
    **约束限制** :
    不涉及
    **取值范围** :
    包含如下4种
    - important ：重要资产
    - common ：一般资产
    - test ：测试资产
    **默认取值** :
    不涉及
  --binding_key
    optional    boolean    query    **参数解释** :
    是否绑定DEW密钥
    **约束限制** :
    不涉及
    **取值范围** :
    true或者false
    **默认取值** :
    不涉及
  --charging_mode
    optional    string    query    **参数解释**：
    收费模式
    **约束限制**:
    不涉及
    **取值范围**:
    - packet_cycle ：包年/包月。
    - on_demand ：按需。
    
    **默认取值**:
    不涉及
  --cluster_id
    optional    string    query    **参数解释**:
    集群ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --detect_result
    optional    string    query    **参数解释**:
    检测结果
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下4种。
      - undetected ：未检测。
      - clean ：无风险。
      - risk ：有风险。
      - scanning ：检测中。
    
    **默认取值**:
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --get_common_login_locations
    optional    boolean    query    **参数解释** :
    是否获取主机常用登录地信息
    **约束限制** :
    不涉及
    **取值范围** :
    true或者false
    **默认取值** :
    不涉及
  --group_id
    optional    string    query    服务器组的唯一标识ID
  --group_name
    optional    string    query    **参数解释**:
    服务器组名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --has_baseline
    optional    boolean    query    **参数解释**:
    存在基线风险
    **约束限制**:
    不涉及
    **取值范围**:
    true或者false
    **默认取值**:
    不涉及
  --has_intrusion
    optional    boolean    query    **参数解释**:
    存在告警事件
    **约束限制**:
    不涉及
    **取值范围**:
    true或者false
    **默认取值**:
    不涉及
  --has_vul
    optional    boolean    query    **参数解释**:
    存在漏洞风险
    **约束限制**:
    不涉及
    **取值范围**:
    true或者false
    **默认取值**:
    不涉及
  --host_id
    optional    string    query    **参数解释**:
    服务器的唯一标识ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --host_id_list
    optional    string    query    **参数解释**:
    服务器ID列表
    **约束限制**:
    不涉及
    **取值范围**:
    单个服务器ID字符长度1-36位
    批量查询服务器ID个数1-100个
    采用逗号分割
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --host_name_list
    optional    string    query    **参数解释**:
    服务器名称列表
    **约束限制**:
    不涉及
    **取值范围**:
    单个服务器名称字符长度1-64位
    批量查询服务器名称个数1-60个
    采用逗号分割
    **默认取值**:
    不涉及
  --host_status
    optional    string    query    **参数解释**:
    主机状态
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下4种。
    - ACTIVE ：正在运行。
    - SHUTOFF ：关机。
    - BUILDING ：创建中。
    - ERROR ：故障。
    
    **默认取值**:
    不涉及
  --incluster
    optional    boolean    query    **参数解释** :
    是否集群内节点
    **约束限制** :
    不涉及
    **取值范围** :
    true或者false
    **默认取值** :
    不涉及
  --install_mode
    optional    boolean    query    **参数解释** :
    是否安装模式场景
    **约束限制** :
    不涉及
    **取值范围** :
    true或者false
    **默认取值** :
    不涉及
  --ip_addr
    optional    string    query    **参数解释**:
    公网或私网IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --label
    optional    string    query    **参数解释** :
    资产标签
    **约束限制** :
    不涉及
    **取值范围** :
    字符长度1-64位
    **默认取值** :
    不涉及
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --os_type
    optional    string    query    **参数解释**:
    操作系统类型
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下2种。
    - Linux ：Linux。
    - Windows ：Windows。
    
    **默认取值**:
    不涉及
  --outside_host
    optional    boolean    query    **参数解释** :
    是否华为云主机
    **约束限制** :
    不涉及
    **取值范围** :
    true或者false
    **默认取值** :
    不涉及
  --policy_group_id
    optional    string    query    **参数解释**:
    策略组ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --policy_group_name
    optional    string    query    **参数解释**:
    策略组名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --private_ip
    optional    string    query    **参数解释**:
    服务器私有IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --private_ip_list
    optional    string    query    **参数解释**:
    服务器私有IP列表
    **约束限制**:
    不涉及
    **取值范围**:
    单个服务器私有IP字符长度1-39位
    批量查询服务器私有IP个数1-100个
    采用逗号分割
    **默认取值**:
    不涉及
  --protect_degradation
    optional    boolean    query    **参数解释** :
    是否防护降级
    **约束限制** :
    不涉及
    **取值范围** :
    true或者false
    **默认取值** :
    不涉及
  --protect_interrupt
    optional    boolean    query    **参数解释** :
    是否防护中断
    **约束限制** :
    不涉及
    **取值范围** :
    true或者false
    **默认取值** :
    不涉及
  --protect_status
    optional    string    query    **参数解释**:
    防护状态
    **约束限制**:
    不涉及
    **取值范围**:
    包含如下3种：
    - closed ：关闭。
    - opened ：开启。
    - protection_exception ：防护异常。
    
    **默认取值**:
    不涉及
  --public_ip
    optional    string    query    **参数解释**:
    服务器弹性IP地址
    **约束限制**:
    不涉及
    **取值范围**:
    IPv4格式（长度7-15位）、IPv6格式（长度15-39位）
    **默认取值**:
    无
  --public_ip_list
    optional    string    query    **参数解释**:
    服务器公网IP列表
    **约束限制**:
    不涉及
    **取值范围**:
    单个服务器公网IP字符长度1-39位
    批量查询服务器公网IP个数1-100个
    采用逗号分割
    **默认取值**:
    不涉及
  --refresh
    optional    boolean    query    **参数解释** :
    是否强制从ECS同步主机
    **约束限制** :
    不涉及
    **取值范围** :
    true或者false
    **默认取值** :
    不涉及
  --server_group
    optional    string    query    **参数解释** :
    资产服务器组
    **约束限制** :
    不涉及
    **取值范围** :
    字符长度1-64位
    **默认取值** :
    不涉及
  --sort_dir
    optional    string    query    **参数解释**:
    排序的顺序
    **约束限制**:
    不涉及
    **取值范围**:
    - asc: 正序
    - desc: 倒序
    
    **默认取值**:
    不涉及
  --sort_key
    optional    string    query    **参数解释**:
    排序字段
    **约束限制**:
    不涉及
    **取值范围**:
    只支持risk_num
    **默认取值**:
    不涉及
  --version
    optional    string    query    **参数解释**：
    主机开通的版本
    **约束限制**:
    不涉及
    **取值范围**：
    包含如下7种输入。
    - hss.version.null ：无。
    - hss.version.basic ：基础版。
    - hss.version.advanced ：专业版。
    - hss.version.enterprise ：企业版。
    - hss.version.premium ：旗舰版。
    - hss.version.wtp ：网页防篡改版。
    - hss.version.container.enterprise：容器版。
    - hss.version.container.wtp：容器网页防篡改增值项。
    
    **默认取值**:
    不涉及
  --vpc_id
    optional    string    query    **参数解释**:
    VPC的ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListHostStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListHostStatus --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "above_version": true,
    "agent_status": "value",
    "agent_upgradable": true,
    "asset_value": "value",
    "binding_key": true,
    "charging_mode": "value",
    "cluster_id": "value",
    "detect_result": "value",
    "enterprise_project_id": "value",
    "get_common_login_locations": true,
    "group_id": "value",
    "group_name": "value",
    "has_baseline": true,
    "has_intrusion": true,
    "has_vul": true,
    "host_id": "value",
    "host_id_list": "value",
    "host_name": "value",
    "host_name_list": "value",
    "host_status": "value",
    "incluster": true,
    "install_mode": true,
    "ip_addr": "value",
    "label": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "outside_host": true,
    "policy_group_id": "value",
    "policy_group_name": "value",
    "private_ip": "value",
    "private_ip_list": "value",
    "protect_degradation": true,
    "protect_interrupt": true,
    "protect_status": "value",
    "public_ip": "value",
    "public_ip_list": "value",
    "refresh": true,
    "server_group": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "version": "value",
    "vpc_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListHostStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    取值0-2097152
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-128位
  data_list.[N].host_id
    string    **参数解释**:
    服务器ID
    **取值范围**:
    字符长度1-128位
  data_list.[N].agent_id
    string    **参数解释**:
    Agent ID
    **取值范围**:
    字符长度1-128位
  data_list.[N].private_ip
    string    **参数解释**:
    私有IP地址
    **取值范围**:
    字符长度1-128位
  data_list.[N].public_ip
    string    **参数解释**:
    弹性公网IP地址
    **取值范围**:
    字符长度1-128位
  data_list.[N].enterprise_project_id
    string    **参数解释**:
    企业项目ID
    **取值范围**:
    字符长度0-256位
  data_list.[N].enterprise_project_name
    string    **参数解释**:
    所属企业项目名称
    **取值范围**:
    字符长度0-256位
  data_list.[N].os_name
    string    **参数解释**:
    系统名称
    **取值范围**:
    字符长度0-128位
  data_list.[N].os_version
    string    **参数解释**:
    系统版本
    **取值范围**:
    字符长度0-256位
  data_list.[N].kernel_version
    string    **参数解释**:
    内核版本
    **取值范围**:
    字符长度0-256位
  data_list.[N].host_status
    string    **参数解释**:
    服务器状态
    **取值范围**:
    包含如下4种。
    - ACTIVE ：运行中。
    - SHUTOFF ：关机。
    - BUILDING ：创建中。
    - ERROR ：故障。
  data_list.[N].agent_status
    string    **参数解释**:
    Agent状态
    **取值范围**:
    包含如下6种。
    - installed ：已安装。
    - not_installed ：未安装。
    - online ：在线。
    - offline ：离线。
    - install_failed ：安装失败。
    - installing ：安装中。
  data_list.[N].install_result_code
    string    **参数解释**:
    安装结果
    **取值范围**:
    包含如下12种。
      - install_succeed ：安装成功。
      - network_access_timeout ：网络不通，访问超时。
      - invalid_port ：无效端口。
      - auth_failed ：认证错误，口令不正确。
      - permission_denied ：权限错误，被拒绝。
      - no_available_vpc ：没有相同VPC的agent在线虚拟机。
      - install_exception ：安装异常。
      - invalid_param ：参数错误。
      - install_failed ：安装失败。
      - package_unavailable ：安装包失效。
      - os_type_not_support ：系统类型错误。
      - os_arch_not_support ：架构类型错误。
  data_list.[N].version
    string    **参数解释**：
    主机开通的版本
    **取值范围**：
    包含如下7种输入。
    - hss.version.null ：无。
    - hss.version.basic ：基础版。
    - hss.version.advanced ：专业版。
    - hss.version.enterprise ：企业版。
    - hss.version.premium ：旗舰版。
    - hss.version.wtp ：网页防篡改版。
    - hss.version.container.enterprise：容器版。
  data_list.[N].protect_status
    string    **参数解释**：
    防护状态
    **取值范围**：
    包含如下3种。
    - closed ：未防护。
    - opened ：防护中。
    - protection_exception ：防护异常。
  data_list.[N].os_image
    string    **参数解释**：
    系统镜像
    **取值范围**：
    字符长度0-128位
  data_list.[N].os_type
    string    **参数解释**：
    操作系统类型
    **取值范围**：
    包含如下2种。
      - Linux ：Linux。
      - Windows ：Windows。
  data_list.[N].os_bit
    string    **参数解释**：
    操作系统位数
    **取值范围**：
    字符长度0-128位
  data_list.[N].detect_result
    string    **参数解释**：
    云主机安全检测结果
    **取值范围**：
    包含如下4种。
    - undetected ：未检测。
    - clean ：无风险。
    - risk ：有风险。
    - scanning ：检测中。
  data_list.[N].expire_time
    integer    **参数解释**：
    试用版到期时间
    **取值范围**：
    -1到4824695185000（-1表示非试用版配额，当值不为-1时为试用版本过期时间）
  data_list.[N].charging_mode
    string    **参数解释**：
    收费模式
    **取值范围**：
    包含如下2种。
      - packet_cycle ：包年/包月。
      - on_demand ：按需。
  data_list.[N].resource_id
    string    **参数解释**：
    主机安全配额ID（UUID）
    **取值范围**：
    字符长度0-128位
  data_list.[N].outside_host
    boolean    **参数解释**：
    是否非华为云机器
    **取值范围**：
    true或者false
  data_list.[N].group_id
    string    **参数解释**：
    服务器组ID
    **取值范围**：
    字符长度0-128位
  data_list.[N].group_name
    string    **参数解释**：
    服务器组名称
    **取值范围**：
    字符长度0-128位
  data_list.[N].policy_group_id
    string    **参数解释**：
    策略组ID
    **取值范围**：
    字符长度0-128位
  data_list.[N].policy_group_name
    string    **参数解释**：
    策略组名称
    **取值范围**：
    字符长度0-128位
  data_list.[N].asset
    integer    **参数解释**：
    资产风险
    **取值范围**：
    0-2097152
  data_list.[N].vulnerability
    integer    **参数解释**：
    漏洞风险总数，包含Linux软件漏洞、Windows系统漏洞、Web-CMS漏洞、应用漏洞
    **取值范围**：
    0-2097152
  data_list.[N].baseline
    integer    **参数解释**：
    基线风险总数，包含配置风险、弱口令
    **取值范围**：
    0-2097152
  data_list.[N].intrusion
    integer    **参数解释**：
    入侵风险总数
    **取值范围**：
    0-2097152
  data_list.[N].asset_value
    string    **参数解释**：
    资产重要性
    **取值范围**：
    包含如下3种
      - important ：重要资产
      - common ：一般资产
      - test ：测试资产
  data_list.[N].labels.[N]
    array<string>    **参数解释**：
    标签列表
    **取值范围**：
    不涉及
  data_list.[N].agent_create_time
    integer    **参数解释**：
    agent安装时间，采用时间戳，默认毫秒
    **取值范围**：
    0-4824695185000
  data_list.[N].agent_update_time
    integer    **参数解释**：
    agent状态修改时间，采用时间戳，默认毫秒
    **取值范围**：
    0-4824695185000
  data_list.[N].agent_version
    string    **参数解释**：
    agent版本
    **取值范围**：
    字符长度0-32位
  data_list.[N].upgrade_status
    string    **参数解释**：
    升级状态
    **取值范围**：
    包含如下4种。
      - not_upgrade ：未升级，也就是默认状态，客户还没有给这台机器下发过升级。
      - upgrading ：正在升级中。
      - upgrade_failed ：升级失败。
      - upgrade_succeed ：升级成功。
  data_list.[N].upgrade_result_code
    string    **参数解释**：
    升级失败原因，只有当upgrade_status为upgrade_failed时才显示
    **取值范围**：
    包含如下6种。
      - package_unavailable ：升级包解析失败，升级文件有错误。
      - network_access_timeout ：下载升级包失败，网络异常。
      - agent_offline ：agent离线。
      - hostguard_abnormal ：agent工作进程异常。
      - insufficient_disk_space ：磁盘空间不足。
      - failed_to_replace_file ：替换文件失败。
  data_list.[N].upgradable
    boolean    **参数解释**：
    该服务器agent是否可升级
    **取值范围**：
    true或者false
  data_list.[N].open_time
    integer    **参数解释**：
    开启防护时间，采用时间戳，默认毫秒
    **取值范围**：
    0-4824695185000
  data_list.[N].protect_interrupt
    boolean    **参数解释**：
    防护是否中断
    **取值范围**：
    true或者false
  data_list.[N].protect_degradation
    boolean    **参数解释**：
    防护是否降级
    **取值范围**：
    true或者false
  data_list.[N].host_sources
    string    **参数解释**：
    服务器来源
    **取值范围**：
    包含如下3种。
      - ecs ：华为云ecs。
      - outside ：非华为云机器。
      - workspace ：华为云workspace。
  data_list.[N].interrupt_reason
    string    **参数解释**：
    防护中断原因
    **取值范围**：
    字符长度1-32位
  data_list.[N].degradation_reason
    string    **参数解释**：
    防护降级原因
    **取值范围**：
    字符长度1-32位
  data_list.[N].key_name
    string    **参数解释**：
    使用的密钥对名称
    **取值范围**：
    字符长度1-32位
  data_list.[N].auto_open_version
    string    **参数解释**：
    cce购买主机
    **取值范围**：
    字符长度1-32位
  data_list.[N].install_progress
    integer    **参数解释**：
    安装进度
    **取值范围**：
    0-100
  data_list.[N].vpc_id
    string    **参数解释**：
    vpc id
    **取值范围**：
    字符长度0-128位
  data_list.[N].common_login_area_codes.[N]
    array<integer>    **参数解释**：
    后台识别服务器常用登录地编号
    **取值范围**：
    不涉及
  data_list.[N].cluster_name
    string    **参数解释**：
    集群名称
    **取值范围**：
    字符长度1-128位
  data_list.[N].cluster_id
    string    **参数解释**：
    集群id
    **取值范围**：
    字符长度1-128位
  data_list.[N].container_type
    integer    是否存在容器环境。
      -0: 否
      -1: 是
  data_list.[N].ransom_protection_status
    string    **参数解释**：
     勒索病毒防护状态
     **取值范围**：
       - closed ：未开启。
       - opened ：防护中。
       - opening ：开启中。
       - closing ：关闭中。
       - protect_failed：防护失败。
       - protect_degraded：防护降级。
  data_list.[N].wtp_protect_status
    string    **参数解释**：
    网页防篡改防护状态
    **取值范围**：
      - closed：未开启
      - opened：防护中
      - opening：开启中
      - closing：关闭中
      - open_failed：防护失败
      - partial_protection：部分防护
      - protection_pause：防护暂停
  data_list.[N].two_factor_auth
    boolean    **参数解释**：
    双因子认证是否开启
    **取值范围**：
      - true：是。
      - false：否。
  data_list.[N].data_center_tag
    string    **参数解释**
    数据中心标识
    **取值范围**  
    字符长度0-128
  data_list.[N].service_provider_name
    string    **参数解释**
    服务商名称
    **取值范围**  
    字符长度0-128
  data_list.[N].node_runtime_info.[N].runtime_type
    string    **参数解释**
    运行时类型
    **取值范围**
    - docker：docker运行时。
    - containerd：containerd运行时。
    - podman：podman运行时。
    - isulad：isulad运行时。
    - crio：crio运行时。
    - unknown：未知运行时。
  data_list.[N].node_runtime_info.[N].runtime_version
    string    **参数解释**
    运行时版本
    **取值范围**
    字符长度0-128
  data_list.[N].node_runtime_info.[N].storage_driver.[N]
    array<string>    **参数解释**
    运行时存储驱动类型
    **取值范围**
    - overlay
    - overlay2
    - aufs
    - devicemapper
  data_list.[N].mode
    string    **参数解释**
    资源限制类型：默认规则or自定义or自适应
    **取值范围**
    取值0-32
  data_list.[N].cpu_limit
    string    **参数解释**
    cpu最大值
    **取值范围**
    字符长度0-32位
  data_list.[N].mem_limit
    string    **参数解释**
    内存最大值
    **取值范围**
    字符长度0-32位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_create_time": 0,
      "agent_id": "2758d2a61598fd9144cfa6b201049e7c0af8c3f1280cd24e3ec95a2f0811a2a2",
      "agent_status": "online",
      "agent_update_time": 0,
      "asset": 0,
      "asset_value": "common",
      "baseline": 0,
      "charging_mode": "packet_cycle",
      "detect_result": "risk",
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "expire_time": -1,
      "group_id": "7c659ea3-006f-4687-9f1c-6d975d955f37",
      "group_name": "default",
      "host_id": "caa958ad-a481-4d46-b51e-6861b8864515",
      "host_name": "ecs-r00431580-ubuntu",
      "host_status": "ACTIVE",
      "intrusion": 0,
      "labels": [
        ""
      ],
      "open_time": 0,
      "os_bit": "64",
      "os_type": "Linux",
      "outside_host": false,
      "policy_group_id": "2758d2a61598fd9144cfa6b201049e7c0af8c3f1280cd24e3ec95a2f0811a2a2",
      "policy_group_name": "wtp_ecs-r00431580-ubuntu(default)",
      "private_ip": "192.168.0.182",
      "protect_interrupt": false,
      "protect_status": "opened",
      "public_ip": "100.85.123.9",
      "resource_id": "60f08ea4-c74e-4a45-be1c-3c057e373af2",
      "version": "hss.version.wtp",
      "vulnerability": 97
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
