# ListNatGatewaySnatRules

查询SNAT规则列表。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/snat_rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --admin_state_up
    optional    boolean    query    解冻/冻结状态。
    取值范围： 
    - true: 解冻
    - false: 冻结
  --cidr
    optional    string    query    可以是网段或者主机格式，与network_id参数二选一。
    Source_type=0时，cidr必须是vpc子网网段的子集(不能相等）;
    Source_type=1时，cidr必须指定专线侧网段。
  --created_at
    optional    string    query    SNAT规则的创建时间，格式是yyyy-mm-dd hh:mm:ss.SSSSSS。
  --description
    optional    string    query    SNAT规则的描述，长度范围小于等于255个字符，不能包含“<”和“>”。
  --floating_ip_address
    optional    string    query    功能说明：弹性公网IP，多个弹性公网IP使用逗号分隔。
    取值范围：最大长度1024字节。
  --floating_ip_id
    optional    string    query    功能说明：弹性公网IP的id，多个弹性公网IP使用逗号分隔。
    取值范围：最大长度4096字节。
  --global_eip_address
    optional    string    query    功能说明：全域弹性公网IP，多个全域弹性公网IP使用逗号分隔。
    取值范围：最大长度1024字节。
  --global_eip_id
    optional    string    query    功能说明：全域弹性公网IP的id，多个全域弹性公网IP使用逗号分隔。
    取值范围：最大长度4096字节。
  --id
    optional    string    query    SNAT规则的ID。
  --limit
    optional    integer    query    功能说明：每页返回的个数。
    取值范围：1~2000。
    默认值：2000。
  --marker
    optional    string    query    分页查询的起始资源ID，表示从指定资源的下一条记录开始查询。
    - 若不传入marker和limit参数，查询结果返回第一页全部资源记录（默认2000条）。
    - 若不传入marker参数，limit为10，查询结果返回第1~10条资源记录。
    - 若marker为第10条记录的资源ID，limit为10，查询结果返回第11~20条资源记录。
    - 若marker为第10条记录的资源ID，不传入limit参数，查询结果返回第11条及之后的资源记录（默认2000条）。
  --nat_gateway_id
    optional    array<string>    query    公网NAT网关实例的ID。
  --network_id
    optional    string    query    规则使用的网络id。与cidr参数二选一。
  --source_type
    optional    integer    query    资源类型。
    取值范围：
    - 0：VPC侧，可以指定network_id 或者cidr
    - 1：专线侧，只能指定cidr
    不输入默认为0（VPC）
  --status
    optional    string    query    SNAT规则的状态。
    取值为: 
    - ACTIVE: 可用
    - PENDING_CREATE: 创建中
    - PENDING_UPDATE: 更新中
    - PENDING_DELETE: 删除中
    - EIP_FREEZED: EIP冻结
    - INACTIVE: 不可用
```

## 请求示例

1. 执行 `hcloud NAT ListNatGatewaySnatRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT ListNatGatewaySnatRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "cidr": "value",
    "created_at": "value",
    "description": "value",
    "floating_ip_address": "value",
    "floating_ip_id": "value",
    "global_eip_address": "value",
    "global_eip_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "nat_gateway_id": [
      "value1"
    ],
    "network_id": "value",
    "source_type": 1,
    "status": "value"
  }
}
```

```bash
hcloud NAT ListNatGatewaySnatRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  snat_rules.[N].id
    string    SNAT规则的ID。
  snat_rules.[N].tenant_id
    string    项目的ID。
  snat_rules.[N].nat_gateway_id
    string    公网NAT网关实例的ID。
  snat_rules.[N].cidr
    string    cidr，可以是网段或者主机格式，与network_id参数二选一。
    Source_type=0时，cidr必须是vpc 子网网段的子集(不能相等）;
    Source_type=1时，cidr必须指定专线侧网段。
  snat_rules.[N].source_type
    integer    资源类型。
    取值范围：
    - 0：VPC侧，可以指定network_id 或者cidr
    - 1：专线侧，只能指定cidr
    不输入默认为0（VPC）
  snat_rules.[N].floating_ip_id
    string    功能说明：弹性公网IP的id，多个弹性公网IP使用逗号分隔。
    取值范围：最大长度4096字节。
  snat_rules.[N].description
    string    SNAT规则的描述，长度范围小于等于255个字符，不能包含“<”和“>”。
  snat_rules.[N].status
    string    SNAT规则的状态。
    取值为： 
    - ACTIVE: 可用
    - PENDING_CREATE: 创建中
    - PENDING_UPDATE: 更新中
    - PENDING_DELETE: 删除中
    - EIP_FREEZED: EIP冻结
    - INACTIVE: 不可用
  snat_rules.[N].created_at
    string    SNAT规则的创建时间，格式是yyyy-mm-dd hh:mm:ss.SSSSSS。
  snat_rules.[N].network_id
    string    规则使用的网络id。与cidr参数二选一。
  snat_rules.[N].admin_state_up
    boolean    解冻/冻结状态。
    取值范围： 
    - true: 解冻
    - false: 冻结
  snat_rules.[N].floating_ip_address
    string    功能说明：弹性公网IP，多个弹性公网IP使用逗号分隔。
  snat_rules.[N].freezed_ip_address
    string    功能说明：冻结的弹性公网IP，多个冻结的弹性公网IP使用逗号分隔。
  snat_rules.[N].global_eip_id
    string    全域弹性公网IP的id。
  snat_rules.[N].global_eip_address
    string    全域弹性公网IP的地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "snat_rules": [
    {
      "admin_state_up": true,
      "created_at": "2017-11-15 15:44:42.595173",
      "description": "my snat rule 01",
      "floating_ip_address": "5.21.11.242",
      "floating_ip_id": "bf99c679-9f41-4dac-8513-9c9228e713e1",
      "freezed_ip_address": "",
      "id": "79195d50-0271-41f1-bded-4c089b2502ff",
      "nat_gateway_id": "cda3a125-2406-456c-a11f-598e10578541",
      "network_id": "9a469561-daac-4c94-88f5-39366e5ea193",
      "source_type": 0,
      "status": "ACTIVE",
      "tenant_id": "d199ba7e0ba64899b2e81518104b1526"
    },
    {
      "admin_state_up": true,
      "created_at": "2017-11-17 07:43:44.830845",
      "description": "my snat rule 01",
      "floating_ip_address": "5.21.11.142,5.21.11.143",
      "floating_ip_id": "6e496fba-abe9-4f5e-9406-2ad8c809ac8c",
      "freezed_ip_address": "5.21.11.142",
      "id": "4a1a10d7-0d9f-4846-8cda-24cffeffef5c",
      "nat_gateway_id": "e824f1b4-4290-4ebc-8322-cfff370dbd1e",
      "network_id": "97e89905-f9c8-4ae3-9856-392b0b2fbe7f",
      "source_type": 0,
      "status": "ACTIVE",
      "tenant_id": "d199ba7e0ba64899b2e81518104b1526"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
