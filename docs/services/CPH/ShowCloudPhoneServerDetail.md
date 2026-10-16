# ShowCloudPhoneServerDetail

根据server_id查询云手机服务器的详细信息。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-phone/servers/{{server_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云手机服务器的唯一标识。
```

## 请求示例

```bash
hcloud CPH ShowCloudPhoneServerDetail --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  server_name
    string    云手机服务器名称，
    不超过65字符，只支持英文字母、数字、汉字、下划线和中划线。
  availability_zone
    string    云手机服务器所在的可用区。[如上海一可用区1为cn-east-3a。](tag:hws,hws_hk,cmcc,ctc)
  server_id
    string    云手机服务器的唯一标识，不超过32个字节。
  server_model_name
    string    云手机服务器规格名称，不超过64个字节。
  phone_model_name
    string    云手机规格名称，不超过64个字节。
  keypair_name
    string    连接云手机所使用的密钥对的名称，不超过64个字节。
  status
    integer    服务器状态。
    - 0、1、3、4：创建中
    - 2：异常
    - 5：正常
    - 8：冻结
    - 10：关机
    - 11：关机中
    - 12：关机失败
    - 13：开机中
  vpc_id
    string    云手机服务器所属虚拟私有云（简称VPC）的ID。网络版本 network_version 取值为“v1”时，表示云手机服务器所属资源租户的VPC ID；取值为“v2”时，表示租户创建服务器时指定 VPC 的 VPC ID。
  cidr
    string    云手机服务器所属虚拟私有云（简称VPC）的网段。网络版本 network_version 取值为“v1”时，表示云手机服务器所属资源租户的VPC CIDR；取值为“v2”时，表示租户创建服务器时指定 VPC 的 VPC CIDR。
  vpc_cidr
    string    云手机服务器所属虚拟私有云（简称VPC）的网段。网络版本 network_version 取值为“v1”时，表示云手机服务器所属资源租户的VPC CIDR；取值为“v2”时，表示租户创建服务器时指定 VPC 的 VPC CIDR。
  subnet_id
    string    云手机服务器所属子网的ID。仅在网络版本 network_version 取值为“v2”时，该取值表示租户创建服务器时指定子网的 ID；网络版本取值为“v1”时，该字段表示云手机服务器所属资源租户的子网ID。
  subnet_cidr
    string    云手机服务器所属子网的网段。网络版本 network_version取值为“v2”时，表示租户创建服务器时指定子网的 CIDR；取值为“v1”时，表示云手机服务器所属资源租户的子网CIDR。
  resource_project_id
    string    云手机服务器的项目ID。用于对使用系统定义网络的服务器创建对等连接，并非租户的项目ID。
  metadata.charging_mode
    integer    计费类型。
    [- 0：包周期](tag:hws,hws_hk,cmcc,ctc)
  metadata.product_id
    string    产品ID，不超过64个字节。
  metadata.order_id
    string    订单ID，不超过64个字节。
  addresses.[N].intranet_ip
    string    云手机服务器的内网IP，过期字段。
  addresses.[N].access_ip
    string    云手机服务器的公网IP，过期字段。
  addresses.[N].server_ip
    string    云手机服务器的内网IP，新增字段。
  addresses.[N].public_ip
    string    云手机服务器的公网IP，新增字段。
  band_widths.[N].band_width_name
    string    云手机服务器的带宽名称。
  band_widths.[N].band_width_id
    string    云手机服务器的带宽唯一标识。
  band_widths.[N].band_width_size
    integer    云手机服务器的带宽大小。
  band_widths.[N].band_width_charge_mode
    integer    云手机服务器带宽的计费方式。
    
    - 0：bandwidth, 按带宽计费
    
    - 1：traffic, 按流量计费
  band_widths.[N].band_width_share_type
    integer    云手机服务器的带宽类型。
    
    - 0：per，独享带宽
    - 1：whole，共享带宽
  band_widths.[N].create_time
    string    带宽创建时间，
    
    时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ。
  band_widths.[N].update_time
    string    带宽更新时间，
    
    时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ。
  volumes.[N].volume_name
    string    云手机服务器的硬盘名称。
  volumes.[N].volume_id
    string    云手机服务器的硬盘唯一标识。
  volumes.[N].volume_size
    integer    云手机服务器的硬盘大小，单位G。
  volumes.[N].volume_type
    string    云手机服务器的硬盘类型。
  volumes.[N].create_time
    string    硬盘创建时间，
    
    时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ。
  volumes.[N].update_time
    string    硬盘更新时间，
    
    时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ。
  share_volume_info.volume_type
    string    共享存储磁盘类型。
  share_volume_info.size
    integer    共享存储大小，单位G。
  share_volume_info.version
    integer    共享存储版本：
    - 0：共享存储1.0
    - 1：共享存储2.0
  network_version
    string    是否为自定义网络的云手机服务器标识。"v1"，非自定义网络的云手机服务器。"v2"，自定义网络的云手机服务器。支持按照网络版本字段进行筛选。
  enterprise_project_id
    string    云手机服务器所属企业项目ID。
  security_groups.[N]
    array<string>    服务器扩展网卡绑定的安全组信息。
    系统定义网络的服务器，该字段返回为空列表。
  create_time
    string    创建时间，
    时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ。
  update_time
    string    更新时间，
    时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "addresses": [
    {
      "access_ip": "10.246.xxx.xxx",
      "intranet_ip": "172.31.22.245",
      "public_ip": "10.246.xxx.xxx",
      "server_ip": "172.31.22.245"
    }
  ],
  "availability_zone": "xxxxxx",
  "cidr": "172.31.0.0/16",
  "create_time": "2020-01-01T00:00:00Z",
  "keypair_name": "KeyPair-1230",
  "metadata": {
    "order_id": "CS2007271727F9XJE",
    "product_id": "OFFI451249149551403012"
  },
  "network_version": "v1",
  "phone_model_name": "kg1.cg.c40.d30SSD.e1v1.old",
  "request_id": "91d5bf46a817466daa25fc5824ab9717",
  "resource_project_id": "06a5b529fa80d28b2f53c014024bed44",
  "security_groups": [],
  "server_id": "6edb89150bc742aa81fc8ac4ff047297",
  "server_model_name": "physical.kg1.4xlarge.cg",
  "server_name": "cph-418540-1620-40-old-1",
  "status": 5,
  "subnet_cidr": "172.31.0.0/16",
  "subnet_id": "5784d2fe-fefd-42f0-a7f1-e88454d8bc0f",
  "update_time": "2020-01-01T00:00:00Z",
  "vpc_cidr": "172.31.0.0/16",
  "vpc_id": "12021c68-730f-41fa-9884-11c616f4c9ad"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
