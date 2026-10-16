# DetachSubNetworkInterface

辅助弹性网卡支持从云服务器网卡之间迁移，用户可以通过此接口从云服务器网卡中解绑辅助弹性网卡，再绑定辅助弹性网卡到其他云服务器网卡上。

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/vpc/sub-network-interfaces/{{sub_network_interface_id}}/detach`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --sub_network_interface_id
    required    string    path    **参数解释**： 辅助弹性网卡的资源ID。
    **取值范围**： 不涉及。
```

## 请求示例

```bash
hcloud VPC DetachSubNetworkInterface/v3 --cli-profile=profileName --project_id=value --sub_network_interface_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    **参数解释**：
    请求ID。
    **取值范围**：
    不涉及。
  sub_network_interface.id
    string    **参数解释**：
    辅助弹性网卡的资源ID。辅助弹性网卡创建成功后，会生成一个辅助弹性网卡 ID，是辅助弹性网卡对应的唯一标识。
    **取值范围**：
    带“-”的标准UUID格式。
  sub_network_interface.virsubnet_id
    string    **参数解释**：
    辅助弹性网卡所在的虚拟子网ID。
    **取值范围**：
    带“-”的标准UUID格式。
  sub_network_interface.private_ip_address
    string    **参数解释**：
    辅助弹性网卡的私有IPv4地址。
    **取值范围**：
    不涉及。
  sub_network_interface.ipv6_ip_address
    string    **参数解释**：
    辅助弹性网卡的私有IPv6地址。
    **取值范围**：
    不涉及。
  sub_network_interface.mac_address
    string    **参数解释**：
    辅助弹性网卡的MAC地址。
    **取值范围**：
    合法的MAC地址，系统随机分配。
  sub_network_interface.parent_device_id
    string    **参数解释**：
    辅助弹性网卡的宿主网卡所属的设备ID。
    **取值范围**：
    带“-”的标准UUID格式。
  sub_network_interface.parent_id
    string    **参数解释**：
    辅助弹性网卡所挂载的弹性网卡的ID。
    **取值范围**：
    带“-”的标准UUID格式。
  sub_network_interface.description
    string    **参数解释**：
    辅助弹性网卡的描述信息。
    **取值范围**：
    0-255个字符，不能包含“<”和“>”。
  sub_network_interface.vpc_id
    string    **参数解释**：
    辅助弹性网卡所属VPC的ID。
    **取值范围**：
    带“-”的标准UUID格式。
  sub_network_interface.vlan_id
    integer    **参数解释**：
    辅助弹性网卡的VLAN ID。
    **取值范围**：
    1-4094
  sub_network_interface.security_groups.[N]
    array<string>    **参数解释**：
    辅助弹性网卡关联的安全组的ID列表。例如："security_groups": ["a0608cbf-d047-4f54-8b28-cd7b59853fff"]。
    **取值范围**：
    如果请求时不指定此参数，辅助弹性网卡创建后会自动关联默认安全组。
  sub_network_interface.tags.[N].key
    string    **参数解释**：
    标签键。
    **取值范围**：
      - 最大长度128个unicode字符， key不能为空。
      - 同一资源的key不能重复。
      - 可以包含的字符范围：
    	- 英文字母
        - 数字
        - 特殊字符：下划线（_）、点（.）、冒号（:）、加号（+）、中划线（-）、等号（=）
        - 中文字符
  sub_network_interface.tags.[N].value
    string    **参数解释**：
    标签值。
    **取值范围**：
      - 每个值最大长度255个unicode字符，value可以为空。
      - 可以包含的字符范围：
    	- 英文字母
        - 数字
        - 特殊字符：下划线（_）、点（.）、冒号（:）、加号（+）、中划线（-）、等号（=）
        - 中文字符
  sub_network_interface.project_id
    string    **参数解释**：
    辅助弹性网卡所属的项目ID。
    **取值范围**：
    不涉及。
  sub_network_interface.created_at
    string    **参数解释**：
    辅助弹性网卡的创建时间。
    **取值范围**：
    不涉及。
  sub_network_interface.updated_at
    string    **参数解释**：
    辅助弹性网卡的更新时间。
    **取值范围**：
    不涉及。
  sub_network_interface.allowed_address_pairs.[N].ip_address
    string    功能说明：IP地址约束：不支持0.0.0.0如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
  sub_network_interface.allowed_address_pairs.[N].mac_address
    string    功能说明：MAC地址
  sub_network_interface.state
    string    **参数解释**：
    辅助弹性网卡的状态。
    **取值范围**：
    - NORMAL：表示辅助弹性网卡已挂载在弹性网卡上。
    - UNBOUND：表示辅助弹性网卡未挂载在弹性网卡上。
  sub_network_interface.instance_id
    string    **参数解释**：
    辅助弹性网卡所属的云服务实例ID，例如RDS实例ID。
    **取值范围**：
    不涉及。
  sub_network_interface.instance_type
    string    **参数解释**：
    辅助弹性网卡所属的云服务实例类型，例如“RDS”。
    **取值范围**：
    不涉及。
  sub_network_interface.scope
    string    **参数解释**：
    辅助弹性网卡所在站点的公网出口信息。
    **取值范围**：
    - center：默认值，表示作用域为中心。
    - 某个AZ ID：表示作用域为具体的AZ。
  sub_network_interface.security_enabled
    boolean    **参数解释**：
    辅助弹性网卡安全使能标记，如果不使能则安全组不生效。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "f0893730b622bf32beea6fa5b387a5dc",
  "sub_network_interface": {
    "allowed_address_pairs": [],
    "created_at": "2025-02-10T08:17:16Z",
    "description": "",
    "id": "f8bb6b2a-6a63-4eca-bb40-d31173ae34ea",
    "instance_id": "",
    "instance_type": "",
    "ipv6_ip_address": "2407:c080:1200:2038:53a4:ad1c:ef34:f4ef",
    "mac_address": "fa:16:3e:26:7e:59",
    "parent_device_id": "",
    "parent_id": "",
    "private_ip_address": "192.168.0.219",
    "project_id": "8c6fb137a48a428aaf9a0229dca4edb3",
    "scope": "center",
    "security_enabled": true,
    "security_groups": [
      "6727c950-9f01-47a2-a7aa-7d3686c4c95b"
    ],
    "state": "UNBOUND",
    "tags": [],
    "virsubnet_id": "08278e6c-61ca-46c1-9fc3-0d4f6c12f193",
    "vlan_id": -1,
    "vpc_id": "c10e1e02-9db2-4bd0-89ef-52536952627e"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
