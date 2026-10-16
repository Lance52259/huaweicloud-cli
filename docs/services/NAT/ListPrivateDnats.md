# ListPrivateDnats

查询DNAT规则列表。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/private-nat/dnat-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --description
    optional    array<string>    query    DNAT规则的描述。长度范围小于等于255个字符，不能包含“<”和“>”。
  --enterprise_project_id
    optional    array<string>    query    企业项目ID。创建DNAT规则时，关联的企业项目ID。
  --gateway_id
    optional    array<string>    query    私网NAT网关实例的ID。
  --id
    optional    array<string>    query    DNAT规则的ID。
  --internal_service_port
    optional    array<string>    query    后端实例的端口号（计算实例、ELBV2、ELBV3、VIP等)。
  --limit
    optional    integer    query    功能说明：每页返回的个数。
    取值范围：1~2000。
    默认值：2000。
  --marker
    optional    string    query    功能说明：分页查询起始的资源ID，为空时查询第一页。
    值从上一次查询的PageInfo中的next_marker或者previous_marker中获取。
  --network_interface_id
    optional    array<string>    query    计算实例、ELBV2、ELBV3、VIP等资源的端口ID。
  --page_reverse
    optional    boolean    query    是否查询前一页。
  --private_ip_address
    optional    array<string>    query    后端资源（计算实例、ELBV2、ELBV3、VIP等）的私网IP地址。
  --protocol
    optional    array<string>    query    DNAT规则协议类型，
    目前支持TCP/tcp/Tcp/tCp/tcP/TCp/tCP/TcP、
    UDP/udp/Udp/uDp/udP/UDp/uDP/UdP、
    ANY/any/Any/aNy/anY/ANy/aNY/AnY。
    分别对应协议号6、17、0。
  --transit_ip_id
    optional    array<string>    query    中转IP的ID。
  --transit_service_port
    optional    array<string>    query    中转IP的端口号。
  --type
    optional    array<string>    query    DNAT规则后端的类型。
    取值：
    - COMPUTE：后端为计算实例。
    - VIP：后端为VIP的实例。
    - ELB：后端为ELBv2的实例。
    - ELBv3：后端为ELBv3的实例。
    - CUSTOMIZE：后端为自定义IP。
```

## 请求示例

1. 执行 `hcloud NAT ListPrivateDnats --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT ListPrivateDnats --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "gateway_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "internal_service_port": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "network_interface_id": [
      "value1"
    ],
    "page_reverse": true,
    "private_ip_address": [
      "value1"
    ],
    "protocol": [
      "value1"
    ],
    "transit_ip_id": [
      "value1"
    ],
    "transit_service_port": [
      "value1"
    ],
    "type": [
      "value1"
    ]
  }
}
```

```bash
hcloud NAT ListPrivateDnats --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dnat_rules.[N].id
    string    DNAT规则的ID。
  dnat_rules.[N].project_id
    string    项目的ID。
  dnat_rules.[N].description
    string    DNAT规则的描述。长度范围小于等于255个字符，不能包含“<”和“>”。
  dnat_rules.[N].transit_ip_id
    string    中转IP的ID。
  dnat_rules.[N].gateway_id
    string    私网NAT网关实例的ID。
  dnat_rules.[N].network_interface_id
    string    网络接口ID，支持计算、ELBV2、ELBV3、VIP等实例的端口。
  dnat_rules.[N].type
    string    DNAT规则后端的类型。
    取值：
    - COMPUTE：后端为计算实例。
    - VIP：后端为VIP的实例。
    - ELB：后端为ELBv2的实例。
    - ELBv3：后端为ELBv3的实例。
    - CUSTOMIZE：后端为自定义IP。
  dnat_rules.[N].protocol
    string    协议类型。
    目前支持TCP/tcp、UDP/udp、ANY/any。
    对应协议号6、17、0。
  dnat_rules.[N].private_ip_address
    string    后端资源（计算实例、ELBV2、ELBV3、VIP等）的私网IP地址。
  dnat_rules.[N].internal_service_port
    string    后端实例的端口号（计算实例、ELBV2、ELBV3、VIP等)。
  dnat_rules.[N].transit_service_port
    string    中转IP的端口号。
  dnat_rules.[N].enterprise_project_id
    string    企业项目ID。创建DNAT规则时，关联的企业项目ID。
  dnat_rules.[N].created_at
    string    DNAT规则的创建时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  dnat_rules.[N].updated_at
    string    DNAT规则的更新时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  dnat_rules.[N].status
    string    私网NAT的DNAT规则状态。
    取值为：
    - ACTIVE：正常运行
    - FROZEN：冻结
    - INACTIVE：不可用
  request_id
    string    请求ID。
  page_info.next_marker
    string    分页查询结果中最后一条记录的ID。通常用于查询下一页。
  page_info.previous_marker
    string    分页查询结果中第一条记录的ID。通常用于配合page_reverse=true查询上一页。
  page_info.current_count
    integer    分页查询资源时，本页的实例的个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dnat_rules": [
    {
      "created_at": "2019-04-29T07:10:01",
      "description": "aa",
      "enterprise_project_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
      "gateway_id": "0adefb29-a6c2-48a5-8637-2be67fa03fec",
      "id": "24dd6bf5-48f2-4915-ad0b-5bb111d39c83",
      "internal_service_port": "0",
      "network_interface_id": "dae9393a-b536-491c-a5a2-72edc1104707",
      "private_ip_address": "192.168.1.72",
      "project_id": "da261828016849188f4dcc2ef94d9da9",
      "protocol": "any",
      "status": "ACTIVE",
      "transit_ip_id": "3faa719d-6d18-4ccb-a5c7-33e65a09663e",
      "transit_service_port": "0",
      "type": "COMPUTE",
      "updated_at": "2019-04-29T07:10:01"
    },
    {
      "created_at": "2019-04-29T07:15:41",
      "description": "aa",
      "enterprise_project_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
      "gateway_id": "0adefb29-a6c2-48a5-8637-2be67fa03fec",
      "id": "25dcdb21-97de-43cd-b476-31637a47f05d",
      "internal_service_port": "0",
      "network_interface_id": "9e2f0dbb-68b2-4c4b-9298-fa4f13187976",
      "private_ip_address": "192.168.1.99",
      "project_id": "da261828016849188f4dcc2ef94d9da9",
      "protocol": "any",
      "status": "ACTIVE",
      "transit_ip_id": "15abdf29-4a68-474c-9963-79c4e6d495d7",
      "transit_service_port": "0",
      "type": "COMPUTE",
      "updated_at": "2019-04-29T07:15:41"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "14338426-6afe-4019-996b-018008113013"
  },
  "request_id": "a7b00469-5a31-4274-bb10-59167243383e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
