# MigrateSubNetworkInterface

批量迁移辅助弹性网卡

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/vpc/sub-network-interfaces/migrate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --migration_info.parent_id
    required    string    body    目的宿主网卡ID
  --migration_info.sub_network_interfaces.[N].{*}
    required    string    body    -
  --dry_run
    optional    boolean    body    功能说明：是否只预检此次请求
    取值范围：
    -true：发送检查请求，不会创建辅助弹性网卡。检查项包括是否填写了必需参数、请求格式、业务限制。如果检查不通过，则返回对应错误。如果检查通过，则返回响应码202。
    -false（默认值）：发送正常请求，并直接创建辅助弹性网卡。
```

## 请求示例

```bash
hcloud VPC MigrateSubNetworkInterface/v3 --cli-profile=profileName --project_id=value --migration_info.parent_id=value --migration_info.sub_network_interfaces.[N].{*}=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "30efa5e6-51af-4779-b645-744afb9d5fb5",
  "sub_network_interfaces": [
    {
      "created_at": "2020-06-28T12:32:38Z",
      "description": "",
      "id": "03abf0c9-b1d8-45a6-8aa6-39a3e1e26178",
      "ipv6_ip_address": null,
      "mac_address": "fa:16:3e:8c:2e:01",
      "parent_device_id": "9af5f2e5-1765-4b86-b342-ece52e785c8b",
      "parent_id": "930b0ce2-c069-4ca3-af21-0da323df98c7",
      "private_ip_address": "192.168.6.60",
      "project_id": "8d53f081ea24444aa95e2bfa942ef6ee",
      "security_enabled": true,
      "security_groups": [
        "6727c950-9f01-47a2-a7aa-7d3686c4c95b"
      ],
      "state": null,
      "tags": [],
      "virsubnet_id": "115b5a84-31dc-4b1e-8de9-bf5a75d2c566",
      "vlan_id": 1392,
      "vpc_id": "63b97e6b-3598-430f-9eb8-1caf06937be8"
    },
    {
      "created_at": "2020-06-28T12:32:39Z",
      "description": "",
      "id": "df26ba8c-f9fc-4bd8-831b-292f18b2a0b7",
      "ipv6_ip_address": null,
      "mac_address": "fa:16:3e:e6:bb:53",
      "parent_device_id": "9af5f2e5-1765-4b86-b342-ece52e785c8b",
      "parent_id": "930b0ce2-c069-4ca3-af21-0da323df98c7",
      "private_ip_address": "192.168.6.226",
      "project_id": "8d53f081ea24444aa95e2bfa942ef6ee",
      "security_enabled": true,
      "security_groups": [
        "6727c950-9f01-47a2-a7aa-7d3686c4c95b"
      ],
      "state": null,
      "tags": [],
      "virsubnet_id": "115b5a84-31dc-4b1e-8de9-bf5a75d2c566",
      "vlan_id": 1102,
      "vpc_id": "63b97e6b-3598-430f-9eb8-1caf06937be8"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
