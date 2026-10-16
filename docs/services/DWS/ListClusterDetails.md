# ListClusterDetails

查询集群详情。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ListClusterDetails --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cluster.id
    string    **参数解释**：
    集群ID。
    **取值范围**：
    不涉及。
  cluster.name
    string    **参数解释**：
    集群名称。
    **取值范围**：
    不涉及。
  cluster.status
    string    **参数解释**：
    集群状态。
    **取值范围**：
    - CREATING：创建中
    - AVAILABLE：可用
    - FAILED：不可用
    - CREATE_FAILED：创建失败
    - DELETING：删除中
    - DELETE_FAILED：删除失败
    - DELETED：已删除
    - FROZEN：普通冻结
    - POLICE_FROZEN：公安冻结
  cluster.version
    string    **参数解释**：
    数据仓库版本。
    **取值范围**：
    不涉及。
  cluster.updated
    string    **参数解释**：
    集群上次修改时间，格式为ISO8601：YYYY-MM-DDThh:mm:ssZ
    **取值范围**：
    不涉及。
  cluster.created
    string    **参数解释**：
    集群创建时间，格式为ISO8601：YYYY-MM-DDThh:mm:ssZ
    **取值范围**：
    不涉及。
  cluster.port
    integer    **参数解释**：
    集群服务端口。
    **取值范围**：
    8000~30000
  cluster.endpoints.[N].connect_info
    string    **参数解释**：
    内网连接信息。
    **取值范围**：
    不涉及。
  cluster.endpoints.[N].jdbc_url
    string    **参数解释**：
    内网JDBC URL。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    jdbc:postgresql://<connect_info>/<YOUR_DATABASE_NAME>
  cluster.nodes.[N].id
    string    **参数解释**：
    集群实例ID。
    **取值范围**：
    不涉及。
  cluster.nodes.[N].status
    string    **参数解释**：
    集群实例状态。
    **取值范围**：
    - 100：创建中
    - 199：空闲
    - 200：可用
    - 300：不可用
    - 303：创建失败
    - 304：删除中
    - 305：删除失败
    - 400：已删除
  cluster.nodes.[N].name
    string    **参数解释**：
    实例名称。
    **取值范围**：
    不涉及。
  cluster.tags.[N].key
    string    **参数解释**：
    标签的键。
    **约束限制**：
    不涉及。
    **取值范围**：
    - 输入标签键的最大长度为128个unicode字符，不能为空字符串，且首尾字符不能为空格；
    - 不能包含“=”,“*”,“<”,“>”,“\\”,“,”,“|”,“/”；
    - 只能包含大写字母（A-Z）、小写字母（a-z）、数字（0-9）和特殊字符（中划线-、下划线_）以及中文字符；
    
    **默认取值**：
    不涉及。
  cluster.tags.[N].value
    string    **参数解释**：
    标签的值。
    **约束限制**：
    不涉及。
    **取值范围**：
    - 输入标签值的最大长度为256个字符，首尾字符不能为空格，可以为空字符串。
    - 不能包含“=”,“*”,“<”,“>”,“\\”,“,”,“|”,“/”。
    - 只能包含大写字母（A-Z）、小写字母（a-z）、数字（0-9）和特殊字符（中划线-、下划线_）以及中文字符。
    
    **默认取值**：
    不涉及。
  cluster.user_name
    string    **参数解释**：
    管理员用户名。
    **取值范围**：
    不涉及。
  cluster.number_of_node
    integer    **参数解释**：
    节点数量。
    **取值范围**：
    不涉及。
  cluster.recent_event
    integer    **参数解释**：
    事件数。
    **取值范围**：
    不涉及。
  cluster.availability_zone
    string    **参数解释**：
    可用区。
    **取值范围**：
    不涉及。
  cluster.enterprise_project_id
    string    **参数解释**：
    企业项目ID，对集群指定企业项目。如果未指定，则使用默认企业项目“default”的ID，即0。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    0
  cluster.vpc_id
    string    **参数解释**：
    虚拟私有云ID。
    **取值范围**：
    不涉及。
  cluster.subnet_id
    string    **参数解释**：
    子网ID。
    **取值范围**：
    不涉及。
  cluster.public_ip.public_bind_type
    string    **参数解释**：
    弹性IP绑定类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - auto_assign：自动绑定。
    - not_use：暂未使用。
    - bind_existing ：使用已有。
    
    **默认取值**：
    null
  cluster.public_ip.eip_id
    string    **参数解释**：
    弹性公网IP的id。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  cluster.public_ip.ip_type
    string    **参数解释**：
    弹性公网IP的类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  cluster.public_ip.eip_address
    string    **参数解释**：
    弹性公网IP的地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  cluster.public_ip.band_width
    integer    **参数解释**：
    弹性公网IP的带宽。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  cluster.public_ip.status
    string    **参数解释**：
    弹性公网IP的状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  cluster.public_ip.error_message
    string    **参数解释**：
    弹性公网IP的错误码。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  cluster.public_endpoints.[N].public_connect_info
    string    **参数解释**：
    公网连接信息。
    **取值范围**：
    不涉及。
  cluster.public_endpoints.[N].jdbc_url
    string    **参数解释**：
    公网JDBC连接串。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    jdbc:postgresql://<public_connect_info>/<YOUR_DATABASE_name>
  cluster.action_progress.{*}
    string    **参数解释**：
    任务信息，由key、value组成。key值为正在进行的任务，value值为正在进行任务的进度。
    **取值范围**：
    key值的有效值包括但不限于以下：
    - CREATING：创建中
    - RESTORING：恢复中
    - SNAPSHOTTING：快照中
    - GROWING：扩容中
    - REBOOTING：重启中
    - SETTING_CONFIGURATION：安全设置配置中
    - CONFIGURING_EXT_DATASOURCE：MRS连接配置中
    - ADD_CN_ING：增加CN中
    - DEL_CN_ING：删除CN中
    - REDISTRIBUTING：重分布中
    - ELB_BINDING：弹性负载均衡绑定中
    - ELB_UNBINDING：弹性负载均衡解绑中
    - ELB_SWITCHING：弹性负载均衡切换中
    - NETWORK_CONFIGURING：网络配置中
    - DISK_EXPANDING：磁盘扩容中
    - ACTIVE_STANDY_SWITCHOVER：主备恢复中
    - CLUSTER_SHRINKING：缩容中
    - SHRINK_CHECKING：缩容检测中
    - FLAVOR_RESIZING：规格变更中
    - MANAGE_IP_BINDING：登录开通中
    - FINE_GRAINED_RESTORING：细粒度恢复中
    - DR_RECOVERING：容灾恢复中
    - REPAIRING：修复中
  cluster.sub_status
    string    **参数解释**：
    “可用”集群状态的子状态。
    **取值范围**：
    有效值包括：
    - NORMAL：正常
    - READONLY：只读
    - REDISTRIBUTING：重分布中
    - REDISTRIBUTION-FAILURE：重分布失败
    - UNBALANCED：非均衡
    - UNBALANCED | READONLY：非均衡，只读
    - DEGRADED：节点故障
    - DEGRADED | READONLY：节点故障，只读
    - DEGRADED | UNBALANCED：节点故障，非均衡
    - UNBALANCED | REDISTRIBUTING：非均衡，重分布中
    - UNBALANCED | REDISTRIBUTION-FAILURE：非均衡，重分布失败
    - READONLY | REDISTRIBUTION-FAILURE：只读，重分布失败
    - UNBALANCED | READONLY | REDISTRIBUTION-FAILURE：非均衡，只读，重分布失败
    - DEGRADED | REDISTRIBUTION-FAILURE：节点故障，重分布失败
    - DEGRADED | UNBALANCED | REDISTRIBUTION-FAILURE：节点故障，非均衡，只读，重分布失败
    - DEGRADED | UNBALANCED | READONLY | REDISTRIBUTION-FAILURE：节点故障，非均衡，只读，重分布失败
    - DEGRADED | UNBALANCED | READONLY：节点故障，非均衡，只读
  cluster.task_status
    string    **参数解释**：
    集群管理任务。
    **取值范围**：
    有效值包括但不限于以下：
    - UNFREEZING：解冻中
    - FREEZING：冻结中
    - RESTORING：恢复中
    - SNAPSHOTTING：快照中
    - GROWING：扩容中
    - REBOOTING：重启中
    - SETTING_CONFIGURATION：安全设置配置中
    - CONFIGURING_EXT_DATASOURCE：MRS连接配置中
    - DELETING_EXT_DATASOURCE：删除MRS连接
    - REBOOT_FAILURE：重启失败
    - RESIZE_FAILURE：扩容失败
    - ADD_CN_ING：增加CN中
    - DEL_CN_ING：删除CN中
    - CREATING_NODE：添加节点
    - CREATE_NODE_FAILED：添加节点失败
    - DELETING_NODE：删除节点
    - DELETE_NODE_FAILED：删除节点失败
    - REDISTRIBUTING：重分布中
    - REDISTRIBUTE_FAILURE：重分布失败
    - WAITING_REDISTRIBUTION：待重分布
    - REDISTRIBUTION_PAUSED：重分布暂停
    - ELB_BINDING：弹性负载均衡绑定中
    - ELB_BIND_FAILED：弹性负载均衡绑定失败
    - ELB_UNBINDING：弹性负载均衡解绑中
    - ELB_UNBIND_FAILED：弹性负载均衡解绑失败
    - ELB_SWITCHING：弹性负载均衡切换中
    - ELB_SWITCHING_FAILED：弹性负载均衡切换失败
    - NETWORK_CONFIGURING：网络配置中
    - NETWORK_CONFIG_FAILED：网络配置失败
    - DISK_EXPAND_FAILED：磁盘扩容失败
    - DISK_EXPANDING：磁盘扩容中
    - ACTIVE_STANDY_SWITCHOVER：主备恢复中
    - ACTIVE_STANDY_SWITCHOVER_FAILURE：主备恢复失败
    - CLUSTER_SHRINK_FAILED：缩容失败
    - CLUSTER_SHRINKING：缩容中
    - SHRINK_CHECK_FAILED：缩容检测失败
    - SHRINK_CHECKING：缩容检测中
    - FLAVOR_RESIZING_FAILED：规格变更失败
    - FLAVOR_RESIZING：规格变更中
    - MANAGE_IP_BIND_FAILED：登录开通失败
    - MANAGE_IP_BINDING：登录开通中
    - ORDER_PENDING：订单待支付
    - FINE_GRAINED_RESTORING：细粒度恢复中
    - DR_RECOVERING：容灾恢复中
  cluster.parameter_group.id
    string    **参数解释**：
    参数组ID。
    **取值范围**：
    不涉及。
  cluster.parameter_group.name
    string    **参数解释**：
    参数组名称。
    **取值范围**：
    不涉及。
  cluster.parameter_group.status
    string    **参数解释**：
    集群参数状态。
    **取值范围**：
    - In-Sync：已同步
    - Applying：应用中
    - Pending-Reboot：需重启生效
    - Sync-Failure：应用失败
  cluster.node_type
    string    **参数解释**：
    集群规格名称。
    **取值范围**：
    集群规格详情请参见[数据仓库规格](https://support.huaweicloud.com/productdesc-dws/dws_01_00018.html)。
  cluster.node_type_id
    string    **参数解释**：
    集群规格ID。
    **取值范围**：
    不涉及。
  cluster.security_group_id
    string    **参数解释**：
    安全组ID。
    **取值范围**：
    不涉及。
  cluster.order_id
    string    **参数解释**：
    订单ID，仅包周期场景返回。非空时可用于区分当前是包周期集群。
    **取值范围**：
    不涉及。
  cluster.private_ip.[N]
    array<string>    **参数解释**：
    内网IP地址列表。
    **取值范围**：
    不涉及。
  cluster.maintain_window.day
    string    **参数解释**：
    每周的维护时间，以天为粒度。
    **取值范围**：
    - Mon：星期一
    - Tue：星期二
    - Wed：星期三
    - Thu：星期四
    - Fri：星期五
    - Sat：星期六
    - Sun：星期日
  cluster.maintain_window.start_time
    string    **参数解释**：
    维护开始时间，显示格式为 HH:mm，时区为GMT+0。
    **取值范围**：
    不涉及。
  cluster.maintain_window.end_time
    string    **参数解释**：
    维护结束时间，显示格式为 HH:mm，时区为GMT+0。
    **取值范围**：
    不涉及。
  cluster.resize_info.target_node_num
    integer    **参数解释**：
    扩容后的节点数量。
    **取值范围**：
    不涉及。
  cluster.resize_info.origin_node_num
    integer    **参数解释**：
    扩容前的节点数量。
    **取值范围**：
    不涉及。
  cluster.resize_info.resize_status
    string    **参数解释**：
    扩容状态。
    **取值范围**：
    - GROWING：扩容中
    - RESIZE_FAILURE：扩容失败。
  cluster.resize_info.start_time
    string    **参数解释**：
    扩容开始时间，格式为ISO8601：YYYY-MM-DDThh:mm:ss
    **取值范围**：
    不涉及。
  cluster.failed_reasons.error_code
    string    **参数解释**：
    错误码。
    **取值范围**：
    不涉及。
  cluster.failed_reasons.error_msg
    string    **参数解释**：
    错误信息。
    **取值范围**：
    不涉及。
  cluster.elb.public_ip
    string    **参数解释**：
    公网ip。
    **取值范围**：
    有效的公网ipv4地址。
  cluster.elb.private_ip
    string    **参数解释**：
    内网ip。
    **取值范围**：
    有效的内网ipv4地址。
  cluster.elb.private_endpoint
    string    **参数解释**：
    Elb终端地址。
    **取值范围**：
    不涉及。
  cluster.elb.name
    string    **参数解释**：
    Elb名称。
    **取值范围**：
    不涉及。
  cluster.elb.id
    string    **参数解释**：
    Elb的ID。
    **取值范围**：
    不涉及。
  cluster.elb.vpc_id
    string    **参数解释**：
    Elb所属VPC的ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster": {
    "action_progress": {
      "SNAPSHOTTING": "20%"
    },
    "availability_zone": "cn-north-4b",
    "created": "2018-02-10T14:28:14Z",
    "endpoints": [
      {
        "connect_info": "dws-1.cn-north-4.dwscloud.com",
        "jdbc_url": "jdbc:postgresql://dws-1.cn-north-4.dwscloud.com/gaussdb"
      }
    ],
    "enterprise_project_id": "0",
    "id": "7d85f602-a948-4a30-afd4-e84f47471c15",
    "maintain_window": {
      "day": "Wed",
      "end_time": "02:00",
      "start_time": "22:00"
    },
    "name": "dws-1",
    "node_type": "dws.m1.xlarge.ultrahigh",
    "nodes": [
      {
        "id": "acaf62a4-41b3-4106-bf6b-2f669d88291e",
        "name": "dws-1-dws-cn-cn-1-1",
        "status": "200"
      },
      {
        "id": "d32de51e-4fcd-4e5a-a9dc-bb903abb494b",
        "name": "dws-1-dws-cn-cn-2-1",
        "status": "200"
      },
      {
        "id": "d71a4a25-c9bc-4ffd-9f4a-e422aef327f9",
        "name": "dws-1-dws-cn-cn-3-1",
        "status": "200"
      }
    ],
    "number_of_node": 3,
    "order_id": "",
    "parameter_group": {
      "id": "157e9cc4-64a8-11e8-adc0-fa7ae01bbebc",
      "name": "Default-Parameter-Group-dws ",
      "status": "In-Sync"
    },
    "port": 8000,
    "private_ip": [
      "192.168.0.12",
      "192.168.0.66"
    ],
    "public_endpoints": [
      {
        "jdbc_url": "jdbc:postgresql://dws-1.cn-north-4.dwscloud.com/gaussdb",
        "public_connect_info": "dws-1.cn-north-4.dwscloud.com"
      }
    ],
    "public_ip": {
      "eip_id": "5c91878e-fcb9-4694-8c50-0118326fd797",
      "public_bind_type": "auto_assign"
    },
    "recent_event": 6,
    "resize_info": {
      "origin_node_num": 3,
      "resize_status": "GROWING",
      "start_time": "2018-02-14T14:28:14Z",
      "target_node_num": 6
    },
    "security_group_id": "dc3ec145-9029-4b39-b5a3-ace5a01f772b",
    "status": "AVAILABLE",
    "sub_status": "READONLY",
    "subnet_id": "bb4495aa-ed3c-4b21-9cd0-426e7d3ec87f",
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      },
      {
        "key": "key2",
        "value": "value2"
      }
    ],
    "task_status": "SNAPSHOTTING",
    "updated": "2018-02-10T14:28:14Z",
    "user_name": "dbadmin",
    "version": "1.2.0",
    "vpc_id": "85b20d7e-9eb7-4b2a-98f3-3c8843ea3574"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
