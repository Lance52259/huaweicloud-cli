# ShowVirsubnet

当您的子网创建成功后，您可以通过调用该接口查询单个子网的详细信息，包括子网的名称、ID、状态等。

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/virsubnets/{{virsubnet_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --virsubnet_id
    required    string    path    **参数解释**：
    子网的资源ID。
    **取值范围**：
    不涉及。
```

## 请求示例

```bash
hcloud VPC ShowVirsubnet/v3 --cli-profile=profileName --project_id=value --virsubnet_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    **参数解释**：
    请求ID。
    **取值范围**：
    不涉及。
  virsubnet.id
    string    **参数解释**：
    子网的资源ID。子网创建成功后，会生成一个子网 ID，是子网对应的唯一标识。
    **取值范围**：
    带“-”的标准UUID格式。
  virsubnet.name
    string    **参数解释**：
    子网的名称。
    **取值范围**：
    1-64个字符，支持数字、字母、中文字符、_(下划线)、-（中划线）、.（点）。
  virsubnet.description
    string    **参数解释**：
    子网的描述信息。
    **取值范围**：
    0-255个字符，不能包含“<”和“>”。
  virsubnet.dns_nameservers.[N]
    array<string>    **参数解释**：
    子网的DNS服务器地址列表。
    **取值范围**：
    不涉及。
  virsubnet.zone_id
    string    **参数解释**：
    子网的可用区ID。
    **取值范围**：
    不涉及。
  virsubnet.vpc_id
    string    **参数解释**：
    子网所属VPC的资源ID。
    **取值范围**：
    不涉及。
  virsubnet.status
    string    **参数解释**：
    子网的状态。
    **取值范围**：
    - ACTIVE：表示子网已挂载到VPC上。
    - UNKNOWN：表示子网还未挂载到VPC上。
    - ERROR：表示子网状态故障。
  virsubnet.project_id
    string    **参数解释**：
    子网所属的项目ID。
    **取值范围**：
    不涉及。
  virsubnet.scope
    string    **参数解释**：
    子网的作用域（边缘云场景）。
    **取值范围**：
    - center：表示作用域为中心。
    - {publicBorderGroup}：表示作用域为具体的公网边界组。公网边界组限制子网的可用区范围，可关联多个边缘可用区。
  virsubnet.subnet_cidrs.[N].id
    string    **参数解释**：
    OpenStack Neutron子网的资源ID。
    **取值范围**：
    带“-”的标准UUID格式。
  virsubnet.subnet_cidrs.[N].ip_version
    string    **参数解释**：
    OpenStack Neutron子网的IP版本。
    **取值范围**：
    - 4：IPv4子网。
    - 6：IPv6子网。
  virsubnet.subnet_cidrs.[N].cidr
    string    **参数解释**：
    OpenStack Neutron子网的IP网段。
    **取值范围**：
    CIDR格式，如IPv4网段：192.168.23.0/24，IPv6网段：2420:2023:410:d5d::/64。
  virsubnet.subnet_cidrs.[N].gateway_ip
    string    **参数解释**：
    OpenStack Neutron子网的网关IP地址。
    **取值范围**：
    不涉及。
  virsubnet.subnet_cidrs.[N].enable_dhcp
    boolean    **参数解释**：
    OpenStack Neutron子网是否开启DHCP功能。
    **取值范围**：
    - true：开启DHCP功能。
    - false：未开启DHCP功能。
  virsubnet.tags.[N].key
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
  virsubnet.tags.[N].value
    string    **参数解释**：
    标签值。
    **取值范围**：
      - 每个值最大长度255个unicode字符，value可以为空。
      - 可以包含的字符范围：
    	- 英文字母
        - 数字
        - 特殊字符：下划线（_）、点（.）、冒号（:）、加号（+）、中划线（-）、等号（=）
        - 中文字符
  virsubnet.extra_dhcp_opts.[N].opt_name
    string    **参数解释**：
    子网配置的NTP地址、DNS域名或租约到期时间的名称。
    **取值范围**：
    - 42：表示子网ntp地址。
    - 15：表示DNS配置的域名，用于向DNS服务器获取IP地址。
    - 51：表示IPv4子网租约到期时间。
    - 651：表示IPv6子网租约到期时间。
  virsubnet.extra_dhcp_opts.[N].opt_value
    string    **参数解释**：
    子网配置的NTP地址、DNS域名或租约到期时间。
    **取值范围**：
    - opt_name配置为“42”，则表示是子网ntp地址，目前只支持IPv4地址，每个IP地址以逗号隔开，IP地址个数不能超过4个，不能存在相同地址。
    - opt_name配置为“15”，则该值表示是DNS配置的域名，用于向DNS服务器获取IP地址。域名只能由字母，数字，中划线组成，中划线不能在开头或末尾。域名可以包含多个字符串，单个字符串不超过63个字符，字符串间以点分隔。域名长度不超过254个字符。
    - opt_name配置为“51”，则该值表示是IPv4子网租约到期时间，取值格式有两种，取-1，表示无限租约；数字+h，数字范围是1~175200，比如5h，默认值为87600h。
    - opt_name配置为“651”，则该值表示是IPv6子网租约到期时间，取值格式有两种，取-1，表示无限租约；数字+h，数字范围是1~175200，比如5h，默认值为2h。
  virsubnet.extra_dhcp_opts.[N].ip_version
    integer    **参数解释**：
    子网的IP版本。
    **取值范围**：
    - 4：默认值，IPv4。
    - 6：IPv6，只有opt_name是“651”时，ip_version为6。
  virsubnet.enable_network_address_usage_metrics
    boolean    **参数解释**：
    是否开启当前子网的IPv4地址使用量指标监控。
    **取值范围**：
    true：开启。
    false：不开启。
  virsubnet.available_ip_address_count
    integer    **参数解释**：
    子网内剩余可用的IPv4地址数量。
    **取值范围**：
    不涉及。
  virsubnet.created_at
    string    **参数解释**：
    子网的创建时间。
    **取值范围**：
    UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  virsubnet.updated_at
    string    **参数解释**：
    子网的更新时间。
    **取值范围**：
    UTC时间格式，yyyy-MM-ddTHH:mm:ss。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "string",
  "virsubnet": {
    "available_ip_address_count": 0,
    "created_at": "string",
    "description": "string",
    "dns_nameservers": [
      "string"
    ],
    "enable_network_address_usage_metrics": true,
    "extra_dhcp_opts": [
      {
        "ip_version": 0,
        "opt_name": "string",
        "opt_value": "string"
      }
    ],
    "id": "string",
    "name": "string",
    "project_id": "string",
    "scope": "string",
    "status": "string",
    "subnet_cidrs": [
      {
        "cidr": "string",
        "enable_dhcp": true,
        "gateway_ip": "string",
        "id": "string",
        "ip_version": "string"
      }
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "updated_at": "string",
    "vpc_id": "string",
    "zone_id": "string"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
