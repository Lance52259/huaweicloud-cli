# ListSubNetworkInterfaces

查询辅助弹性网卡列表，单次查询最多返回2000条数据

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/sub-network-interfaces`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --description
    optional    array<string>    query    功能说明：辅助弹性网卡的描述信息，支持多个同时过滤
    使用场景：通过描述信息过滤辅助弹性网卡
  --enable_eip
    optional    boolean    query    **参数解释**：
    辅助弹性网卡是否关联EIP，可以通过此字段过滤辅助弹性网卡，不支持传入多个值进行过滤。
    **取值范围**：
      - true：辅助弹性网卡已关联EIP
      - false：辅助弹性网卡未关联EIP
    **约束限制**：
    不涉及。
    **默认取值**：
    不涉及。
  --enterprise_project_id
    optional    string    query    **参数解释**：
    辅助弹性网卡所属企业项目的ID。可以使用该字段过滤某个企业项目下的辅助弹性网卡。
    **取值范围**：
    - 最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
    - 若需要查询当前用户所有企业项目绑定的辅助弹性网卡，请传参all_granted_eps。
    **约束限制**：
    不涉及。
    **默认取值**：
    不涉及。
  --id
    optional    array<string>    query    功能说明：辅助弹性网卡ID，支持多ID过滤
    使用场景：查询需要的多个辅助弹性网卡信息
  --instance_id
    optional    array<string>    query    **参数解释**：
    辅助弹性网卡所属云服务实例的ID，例如RDS实例的ID，可以通过此字段过滤辅助弹性网卡，支持传入多个ID过滤。
    **取值范围**：
    不涉及。
    **约束限制**：
    不涉及。
    **默认取值**：
    不涉及。
  --instance_type
    optional    array<string>    query    **参数解释**：
    辅助弹性网卡所属云服务实例的类型，例如“RDS”，可以通过此字段过滤辅助弹性网卡，支持传入多个实例类型过滤。
    **取值范围**：
    不涉及。
    **约束限制**：
    不涉及。
    **默认取值**：
    不涉及。
  --ipv6_ip_address
    optional    array<string>    query    **参数解释**：
    辅助弹性网卡的IPv6地址，可以通过此字段过滤辅助弹性网卡，支持传入多个IP地址过滤。
    **取值范围**：
    不涉及。
    **约束限制**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    功能说明：每页返回的个数
    取值范围：0-2000
  --mac_address
    optional    array<string>    query    功能说明：辅助弹性网卡的mac地址，支持多个同时过滤
    使用场景：使用mac地址精确过滤辅助弹性网卡
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --parent_device_id
    optional    array<string>    query    **参数解释**：
    辅助弹性网卡的宿主网卡所属的设备ID，可以通过此字段过滤辅助弹性网卡，支持传入多个ID过滤。
    **取值范围**：
    不涉及。
    **约束限制**：
    不涉及。
    **默认取值**：
    不涉及。
  --parent_id
    optional    array<string>    query    功能说明：辅助弹性网卡的宿主网卡的ID，支持多ID过滤
    使用场景：过滤单个或多个宿主网卡下存在的辅助弹性网卡
  --private_ip_address
    optional    array<string>    query    功能说明：辅助弹性网卡的私有IPv4地址，支持多个地址同时过滤
    使用场景：通过单个或者多个ip地址过滤查询辅助弹性网卡
  --scope
    optional    string    query    **参数解释**：
    辅助弹性网卡所在站点的公网出口信息，可以通过此字段过滤辅助弹性网卡。
    **取值范围**：
    不涉及。
    **约束限制**：
    不涉及。
    **默认取值**：
    不涉及。
  --security_groups
    optional    array<string>    query    **参数解释**：
    辅助弹性网卡关联的安全组ID，可以通过此字段过滤辅助弹性网卡，支持传入多个安全组ID过滤。[获取方式请参见[查询安全组列表](vpc_apiv3_0011.xml)。](tag:hws,hws_hk,hws_test)
    **取值范围**：
    不涉及。
    **约束限制**：
    不涉及。
    **默认取值**：
    不涉及。
  --state
    optional    array<string>    query    **参数解释**：
    辅助弹性网卡的状态，可以通过此字段过滤辅助弹性网卡，支持传入多个状态过滤。
    **取值范围**：
    NORMAL：过滤出已挂载在弹性网卡上的辅助弹性网卡
    UNBOUND：过滤出未挂载在弹性网卡上的辅助弹性网卡
    **约束限制**：
    不涉及。
    **默认取值**：
    不涉及。
  --virsubnet_id
    optional    array<string>    query    功能说明：辅助弹性网卡所属虚拟子网的ID，支持多个ID过滤
    使用场景：过滤需要的单个或者多个虚拟子网下的辅助弹性网卡
  --vlan_id
    optional    array<integer>    query    **参数解释**：
    辅助弹性网卡的VLAN ID，可以通过此字段过滤辅助弹性网卡，支持传入多个VLAN ID过滤。
    **取值范围**：
    1-4094。
    **约束限制**：
    不涉及。
    **默认取值**：
    不涉及。
  --vpc_id
    optional    array<string>    query    功能说明：辅助弹性网卡所属的VPC_ID，支持多ID过滤
    使用场景：过滤单个或多个VPC下的辅助弹性网卡信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPC ListSubNetworkInterfaces/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListSubNetworkInterfaces/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": [
      "value1"
    ],
    "enable_eip": true,
    "enterprise_project_id": "value",
    "id": [
      "value1"
    ],
    "instance_id": [
      "value1"
    ],
    "instance_type": [
      "value1"
    ],
    "ipv6_ip_address": [
      "value1"
    ],
    "limit": 1,
    "mac_address": [
      "value1"
    ],
    "marker": "value",
    "parent_device_id": [
      "value1"
    ],
    "parent_id": [
      "value1"
    ],
    "private_ip_address": [
      "value1"
    ],
    "scope": "value",
    "security_groups": [
      "value1"
    ],
    "state": [
      "value1"
    ],
    "virsubnet_id": [
      "value1"
    ],
    "vlan_id": [
      "value1"
    ],
    "vpc_id": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPC ListSubNetworkInterfaces/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    1、功能说明：请求ID
    2、取值范围：标准UUID
    3、约束：N/A
    4、默认值：N/A
    5、权限：N/A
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
  page_info.previous_marker
    string    当前页第一条记录
  page_info.current_count
    integer    当前页总数
  page_info.next_marker
    string    当前页最后一条记录，最后一页时无next_marker字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "55761e2d-8f72-42c0-9874-98e9885bf0fe",
    "previous_marker": "2be868f2-f7c9-48db-abc0-eea0b9105b0d"
  },
  "request_id": "e4cb9e3a-7b99-41c9-afd8-1630fe313299",
  "sub_network_interfaces": [
    {
      "created_at": "2020-05-19T01:16:25",
      "description": null,
      "id": "2be868f2-f7c9-48db-abc0-eea0b9105b0d",
      "ipv6_ip_address": null,
      "mac_address": "fa:16:3e:48:f8:6f",
      "parent_device_id": "1ab01f1d-4ef7-4d83-82be-802b3aca0223",
      "parent_id": "637748df-2986-4350-8303-95d259580fb3",
      "private_ip_address": "10.0.0.225",
      "project_id": "8c6fb137a48a428aaf9a0229dca4edb3",
      "security_groups": [
        "6727c950-9f01-47a2-a7aa-7d3686c4c95b"
      ],
      "tags": [],
      "virsubnet_id": "08278e6c-61ca-46c1-9fc3-0d4f6c12f193",
      "vlan_id": 2787,
      "vpc_id": "63b97e6b-3598-430f-9eb8-1caf06937be8"
    },
    {
      "created_at": "2020-05-19T01:16:31",
      "description": null,
      "id": "55761e2d-8f72-42c0-9874-98e9885bf0fe",
      "ipv6_ip_address": null,
      "mac_address": "fa:16:3e:c2:2c:ba",
      "parent_device_id": "1ab01f1d-4ef7-4d83-82be-802b3aca0223",
      "parent_id": "637748df-2986-4350-8303-95d259580fb3",
      "private_ip_address": "10.0.3.55",
      "project_id": "8c6fb137a48a428aaf9a0229dca4edb3",
      "security_groups": [
        "6727c950-9f01-47a2-a7aa-7d3686c4c95b"
      ],
      "tags": [],
      "virsubnet_id": "08278e6c-61ca-46c1-9fc3-0d4f6c12f193",
      "vlan_id": 799,
      "vpc_id": "63b97e6b-3598-430f-9eb8-1caf06937be8"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
