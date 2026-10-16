# BatchCreateSubNetworkInterface

批量创建辅助弹性网卡

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/vpc/sub-network-interfaces/batch-create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --count
    required    integer    body    批量创建辅助弹性网卡的个数
  --sub_network_interface.parent_id
    required    string    body    功能说明：宿主网络接口的ID
    取值范围：标注UUID
    约束：必须是实际存在的端口ID
  --sub_network_interface.virsubnet_id
    required    string    body    功能说明：虚拟子网ID
    取值范围：标准UUID
  --dry_run
    optional    boolean    body    功能说明：是否只预检此次请求
    取值范围：
    -true：发送检查请求，不会创建辅助弹性网卡。检查项包括是否填写了必需参数、请求格式、业务限制。如果检查不通过，则返回对应错误。如果检查通过，则返回响应码202。
    -false（默认值）：发送正常请求，并直接创建辅助弹性网卡。
  --sub_network_interface.allowed_address_pairs.[N].ip_address
    optional    string    body    功能说明：IP地址约束：不支持0.0.0.0如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
  --sub_network_interface.allowed_address_pairs.[N].mac_address
    optional    string    body    功能说明：MAC地址
  --sub_network_interface.description
    optional    string    body    功能说明：辅助弹性网卡的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  --sub_network_interface.instance_id
    optional    string    body    功能说明：辅助弹性网卡所属实例ID，例如RDS实例ID
    约束： 1-64个字符
  --sub_network_interface.instance_type
    optional    string    body    功能说明：辅助弹性网卡所属实例类型，例如“RDS”
    约束：1-64个字符
  --sub_network_interface.ipv6_enable
    optional    boolean    body    功能说明：辅助弹性网卡是否启用ipv6地址
    取值范围：true（开启)，false（关闭）
    默认值：false
  --sub_network_interface.project_id
    optional    string    body    功能说明：辅助弹性网卡所属的项目ID
    取值范围：标准UUID
    约束：只有管理员有权限指定
  --sub_network_interface.security_groups.[N]
    optional    array<string>    body    功能说明：安全组的ID列表；例如："security_groups": ["a0608cbf-d047-4f54-8b28-cd7b59853fff"]
    取值范围：默认值为系统默认安全组
  --sub_network_interface.tags.[N].key
    optional    string    body    功能说明：标签键
    约束：同一资源的key值不能重复。
  --sub_network_interface.tags.[N].value
    optional    string    body    功能说明：标签值
```

## 请求示例

1. 执行 `hcloud VPC BatchCreateSubNetworkInterface/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC BatchCreateSubNetworkInterface/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "count": 1,
    "dry_run": true,
    "sub_network_interface": {
      "allowed_address_pairs": [
        {
          "ip_address": "value",
          "mac_address": "value"
        }
      ],
      "description": "value",
      "instance_id": "value",
      "instance_type": "value",
      "ipv6_enable": true,
      "parent_id": "value",
      "project_id": "value",
      "security_groups": [
        {}
      ],
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "virsubnet_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VPC BatchCreateSubNetworkInterface/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求ID
  sub_network_interfaces.[N].id
    string    **参数解释**：
    辅助弹性网卡的资源ID。辅助弹性网卡创建成功后，会生成一个辅助弹性网卡 ID，是辅助弹性网卡对应的唯一标识。
    **取值范围**：
    带“-”的标准UUID格式。
  sub_network_interfaces.[N].virsubnet_id
    string    **参数解释**：
    辅助弹性网卡所在的虚拟子网ID。
    **取值范围**：
    带“-”的标准UUID格式。
  sub_network_interfaces.[N].private_ip_address
    string    **参数解释**：
    辅助弹性网卡的私有IPv4地址。
    **取值范围**：
    不涉及。
  sub_network_interfaces.[N].ipv6_ip_address
    string    **参数解释**：
    辅助弹性网卡的私有IPv6地址。
    **取值范围**：
    不涉及。
  sub_network_interfaces.[N].mac_address
    string    **参数解释**：
    辅助弹性网卡的MAC地址。
    **取值范围**：
    合法的MAC地址，系统随机分配。
  sub_network_interfaces.[N].parent_device_id
    string    **参数解释**：
    辅助弹性网卡的宿主网卡所属的设备ID。
    **取值范围**：
    带“-”的标准UUID格式。
  sub_network_interfaces.[N].parent_id
    string    **参数解释**：
    辅助弹性网卡所挂载的弹性网卡的ID。
    **取值范围**：
    带“-”的标准UUID格式。
  sub_network_interfaces.[N].description
    string    **参数解释**：
    辅助弹性网卡的描述信息。
    **取值范围**：
    0-255个字符，不能包含“<”和“>”。
  sub_network_interfaces.[N].vpc_id
    string    **参数解释**：
    辅助弹性网卡所属VPC的ID。
    **取值范围**：
    带“-”的标准UUID格式。
  sub_network_interfaces.[N].vlan_id
    integer    **参数解释**：
    辅助弹性网卡的VLAN ID。
    **取值范围**：
    1-4094
  sub_network_interfaces.[N].security_groups.[N]
    array<string>    **参数解释**：
    辅助弹性网卡关联的安全组的ID列表。例如："security_groups": ["a0608cbf-d047-4f54-8b28-cd7b59853fff"]。
    **取值范围**：
    如果请求时不指定此参数，辅助弹性网卡创建后会自动关联默认安全组。
  sub_network_interfaces.[N].tags.[N].key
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
  sub_network_interfaces.[N].tags.[N].value
    string    **参数解释**：
    标签值。
    **取值范围**：
      - 每个值最大长度255个unicode字符，value可以为空。
      - 可以包含的字符范围：
    	- 英文字母
        - 数字
        - 特殊字符：下划线（_）、点（.）、冒号（:）、加号（+）、中划线（-）、等号（=）
        - 中文字符
  sub_network_interfaces.[N].project_id
    string    **参数解释**：
    辅助弹性网卡所属的项目ID。
    **取值范围**：
    不涉及。
  sub_network_interfaces.[N].created_at
    string    **参数解释**：
    辅助弹性网卡的创建时间。
    **取值范围**：
    不涉及。
  sub_network_interfaces.[N].updated_at
    string    **参数解释**：
    辅助弹性网卡的更新时间。
    **取值范围**：
    不涉及。
  sub_network_interfaces.[N].allowed_address_pairs.[N].ip_address
    string    功能说明：IP地址约束：不支持0.0.0.0如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
  sub_network_interfaces.[N].allowed_address_pairs.[N].mac_address
    string    功能说明：MAC地址
  sub_network_interfaces.[N].state
    string    **参数解释**：
    辅助弹性网卡的状态。
    **取值范围**：
    - NORMAL：表示辅助弹性网卡已挂载在弹性网卡上。
    - UNBOUND：表示辅助弹性网卡未挂载在弹性网卡上。
  sub_network_interfaces.[N].instance_id
    string    **参数解释**：
    辅助弹性网卡所属的云服务实例ID，例如RDS实例ID。
    **取值范围**：
    不涉及。
  sub_network_interfaces.[N].instance_type
    string    **参数解释**：
    辅助弹性网卡所属的云服务实例类型，例如“RDS”。
    **取值范围**：
    不涉及。
  sub_network_interfaces.[N].scope
    string    **参数解释**：
    辅助弹性网卡所在站点的公网出口信息。
    **取值范围**：
    - center：默认值，表示作用域为中心。
    - 某个AZ ID：表示作用域为具体的AZ。
  sub_network_interfaces.[N].security_enabled
    boolean    **参数解释**：
    辅助弹性网卡安全使能标记，如果不使能则安全组不生效。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "344544c1-d053-4ad3-b673-900a0e01db7e",
  "sub_network_interfaces": [
    {
      "description": "",
      "id": "d1f8094c-bb3d-43c5-b625-52dd43eab451",
      "ipv6_ip_address": "2001:db8:a583:5d:11e8:b908:4fe6:9802",
      "mac_address": "fa:16:3e:97:1f:f5",
      "parent_device_id": "11185aa2-4e08-4d9e-87ed-84817280eaa7",
      "parent_id": "8b6c46f1-c68d-4bba-a922-2d97da185af5",
      "private_ip_address": "192.168.6.245",
      "project_id": "8c6fb137a48a428aaf9a0229dca4edb3",
      "security_groups": [
        "6727c950-9f01-47a2-a7aa-7d3686c4c95b"
      ],
      "tags": [],
      "virsubnet_id": "115b5a84-31dc-4b1e-8de9-bf5a75d2c566",
      "vlan_id": 41,
      "vpc_id": null
    },
    {
      "description": "",
      "id": "0dce57ab-00de-443b-a7fe-e8ff68bd95bc",
      "ipv6_ip_address": "2001:db8:a583:5d:6c22:8ea2:c061:a802",
      "mac_address": "fa:16:3e:5a:61:84",
      "parent_device_id": "11185aa2-4e08-4d9e-87ed-84817280eaa7",
      "parent_id": "8b6c46f1-c68d-4bba-a922-2d97da185af5",
      "private_ip_address": "192.168.6.75",
      "project_id": "8c6fb137a48a428aaf9a0229dca4edb3",
      "security_groups": [
        "6727c950-9f01-47a2-a7aa-7d3686c4c95b"
      ],
      "tags": [],
      "virsubnet_id": "115b5a84-31dc-4b1e-8de9-bf5a75d2c566",
      "vlan_id": 42,
      "vpc_id": null
    },
    {
      "description": "",
      "id": "1eca03ee-c0f1-4434-9c4c-87fe4426718c",
      "ipv6_ip_address": "2001:db8:a583:5d:2b45:a3ae:17db:ec02",
      "mac_address": "fa:16:3e:b8:ec:6d",
      "parent_device_id": "11185aa2-4e08-4d9e-87ed-84817280eaa7",
      "parent_id": "8b6c46f1-c68d-4bba-a922-2d97da185af5",
      "private_ip_address": "192.168.6.194",
      "project_id": "8c6fb137a48a428aaf9a0229dca4edb3",
      "security_groups": [
        "6727c950-9f01-47a2-a7aa-7d3686c4c95b"
      ],
      "tags": [],
      "virsubnet_id": "115b5a84-31dc-4b1e-8de9-bf5a75d2c566",
      "vlan_id": 43,
      "vpc_id": null
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
