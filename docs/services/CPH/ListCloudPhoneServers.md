# ListCloudPhoneServers

分页查询云手机服务器，云手机服务器列表按照创建时间进行降序排列。分页查询可以指定offset以及limit。如果不存在云手机服务器，则返回空列表。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-phone/servers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --create_since
    optional    integer    query    查询的起始时间戳。
  --create_until
    optional    integer    query    查询的结束时间戳。
  --limit
    optional    integer    query    每页返回的资源个数。取值范围：1~100（默认值为100），一般设置为10、20、50。
  --network_version
    optional    string    query    云手机服务器是否为自定义网络标识。
    - v1：系统定义网络的云手机服务器
    - v2：自定义网络的云手机服务器
  --offset
    optional    integer    query    偏移量为一个大于等于0整数，表示查询该偏移量后面的所有的资源数，默认值为0。
  --phone_model_name
    optional    string    query    手机规格名称。
  --server_id
    optional    string    query    云手机服务器的唯一标识。
  --server_name
    optional    string    query    云手机服务器名称，支持模糊查询。
  --status
    optional    integer    query    服务器状态。
    - 0、1、3、4：创建中
    - 2：异常
    - 5：正常
    - 8：冻结
    - 10：关机
    - 11：关机中
    - 12：关机失败
    - 13：开机中
```

## 请求示例

1. 执行 `hcloud CPH ListCloudPhoneServers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH ListCloudPhoneServers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_since": 1,
    "create_until": 1,
    "limit": 1,
    "network_version": "value",
    "offset": 1,
    "phone_model_name": "value",
    "server_id": "value",
    "server_name": "value",
    "status": 1
  }
}
```

```bash
hcloud CPH ListCloudPhoneServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  count
    integer    实例总数。
  servers.[N].server_name
    string    云手机服务器名称，不超过65字符，只支持英文字母、数字、汉字、下划线和中划线。
  servers.[N].availability_zone
    string    云手机服务器所在的可用区。[如上海一可用区1为cn-east-3a。](tag:hws,hws_hk,cmcc,ctc)
  servers.[N].server_id
    string    云手机服务器的唯一标识，不超过32个字节。
  servers.[N].server_model_name
    string    云手机服务器规格名称，不超过64个字节。
  servers.[N].phone_model_name
    string    云手机规格名称，不超过64个字节。
  servers.[N].keypair_name
    string    连接云手机所使用的密钥对的名称，不超过64个字节。
  servers.[N].status
    integer    服务器状态。
    - 0、1、3、4：创建中
    - 2：异常
    - 5：正常
    - 8：冻结
    - 10：关机
    - 11：关机中
    - 12：关机失败
    - 13：开机中
  servers.[N].vpc_id
    string    云手机服务器所属虚拟私有云（简称VPC）的ID。 网络版本network_version取值为“v1”时，表示云手机服务器所属资源租户的VPC ID；取值为“v2”时，表示租户创建服务器时指定VPC的 VPC ID。
  servers.[N].cidr
    string    云手机服务器所属虚拟私有云（简称VPC）的网段。网络版本 network_version 取值为“v1”时，表示云手机服务器所属资源租户的VPC CIDR；取值为“v2”时，表示租户创建服务器时指定 VPC 的 VPC CIDR。
  servers.[N].vpc_cidr
    string    云手机服务器所属虚拟私有云（简称VPC  网络版本 network_version 取值为“v1”时，表示云手机服务器所属资源租户的VPC CIDR；取值为“v2”时，表示租户创建服务器时指定 VPC 的 VPC CIDR
  servers.[N].subnet_id
    string    云手机服务器所属子网的ID。仅在网络版本 network_version 取值为“v2”时，该取值表示租户创建服务器时指定子网的 ID，网络版本取值为“v1”时，该字段表示云手机服务器所属资源租户的子网ID。
  servers.[N].subnet_cidr
    string    云手机服务器所属子网网段。网络版本 network_version 取值为“v2”时，表示租户创建服务器时指定子网的 CIDR; 取值为“v1”时，表示云手机服务器所属资源租户的子网CIDR。
  servers.[N].addresses.[N].intranet_ip
    string    云手机服务器的内网IP，过期字段。
  servers.[N].addresses.[N].access_ip
    string    云手机服务器的公网IP，过期字段。
  servers.[N].addresses.[N].server_ip
    string    云手机服务器的内网IP，新增字段。
  servers.[N].addresses.[N].public_ip
    string    云手机服务器的公网IP，新增字段。
  servers.[N].resource_project_id
    string    云手机服务器的项目ID。用于对使用系统定义网络的服务器创建对等连接，并非租户的项目ID。
  servers.[N].metadata.product_id
    string    产品ID，不超过64个字节。
  servers.[N].metadata.order_id
    string    订单ID，不超过64个字节。
  servers.[N].metadata.charging_mode
    integer    计费类型。
    [- 0：包周期](tag:hws,hws_hk,cmcc,ctc)
    [- 1：按需](tag:fcs)
  servers.[N].network_version
    string    是否为自定义网络的云手机服务器标识。"v1"，非自定义网络的云手机服务器。  "v2"，自定义网络的云手机服务器。支持按照网络版本字段进行筛选。
  servers.[N].enterprise_project_id
    string    云手机服务器所属企业项目ID。
  servers.[N].create_time
    string    创建时间，
    时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ。
  servers.[N].update_time
    string    更新时间，
    时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "request_id": "4336f6c61d2048c6b58b4368d9d95ecd",
  "servers": [
    {
      "addresses": [
        {
          "access_ip": "10.246.175.190",
          "intranet_ip": "192.168.0.62",
          "public_ip": "10.246.175.190",
          "server_ip": "192.168.0.62"
        },
        {
          "access_ip": "10.246.171.245",
          "intranet_ip": "192.168.0.169",
          "public_ip": "10.246.171.245",
          "server_ip": "192.168.0.169"
        }
      ],
      "availability_zone": "xxxxxx",
      "cidr": "192.168.0.0/16",
      "create_time": "2021-11-11T08:33:40Z",
      "keypair_name": "keypair01",
      "metadata": {
        "charging_mode": 0,
        "order_id": "CS21111116336E8RX",
        "product_id": "00301-221014-0--0"
      },
      "network_version": "v2",
      "phone_model_name": "rx1.cp.c105.d6.e5v5",
      "resource_project_id": "06a5b529fa80d28b2f53c014024bed44",
      "server_id": "4aff349ab539452a85ac5d7442b39377",
      "server_model_name": "physical.rx1.xlarge",
      "server_name": "cph-edgr-1",
      "status": 2,
      "subnet_cidr": "192.168.0.0/24",
      "subnet_id": "c7f9983d-03ca-4a2e-a0e1-d6bd97174669",
      "update_time": "2021-11-11T09:28:30Z",
      "vpc_cidr": "192.168.0.0/16",
      "vpc_id": "9a11e291-967f-4dd6-99bd-9be54f10583c"
    },
    {
      "addresses": [
        {
          "access_ip": "88.88.48.151",
          "intranet_ip": "172.31.185.82",
          "public_ip": "88.88.48.151",
          "server_ip": "172.31.185.82"
        }
      ],
      "availability_zone": "xxxxxx",
      "cidr": "172.31.0.0/16",
      "create_time": "2021-08-30T07:17:40Z",
      "keypair_name": "KeyPair-2",
      "metadata": {
        "charging_mode": 0,
        "order_id": "CS21083015171L1CA",
        "product_id": "OFFI635412973496623104"
      },
      "network_version": "v1",
      "phone_model_name": "kg1m.cg.c60.d20SSD.e1v1",
      "resource_project_id": "06a5b529fa80d28b2f53c014024bed44",
      "server_id": "6d74b672216d40f39377a99e7f95aa95",
      "server_model_name": "physical.kg1m.4xlarge.cg",
      "server_name": "cph-igfp-2",
      "status": 2,
      "subnet_cidr": "172.31.0.0/16",
      "subnet_id": "92cf2447-163c-4fe8-897b-fd262ab6b134",
      "update_time": "2021-11-05T09:07:57Z",
      "vpc_cidr": "172.31.0.0/16",
      "vpc_id": "12021c68-730f-41fa-9884-11c616f4c9ad"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
