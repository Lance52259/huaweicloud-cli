# ShowElasticCloudPhoneDetail

查询弹性云手机实例的详细信息。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/elastic-cloud-phones/{{elastic_cloud_phone_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --elastic_cloud_phone_id
    required    string    path    弹性实例id。
```

## 请求示例

```bash
hcloud CPH ShowElasticCloudPhoneDetail --cli-profile=profileName --project_id=value --elastic_cloud_phone_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID，不超过32个字节
  name
    string    云手机实例名称，不超过65个字符
  id
    string    云手机实例唯一标识，不超过36个字节
  model_name
    string    云手机实例规格名称，不超过64个字节
  keypair_name
    string    连接云手机实例所使用的密钥对的名称，不超过64个字节。
  image_id
    string    云手机实例镜像ID，不超过36个字节。
  image_name
    string    云手机实例镜像名称。
  image_version
    string    云手机实例镜像版本。
  addresses.[N].private_ip
    string    云手机实例的内网IPv4地址。
  addresses.[N].public_ip
    string    云手机实例的公网IP。
  addresses.[N].private_ipv6
    string    云手机实例的IPv6地址。
  status
    string    云手机实例状态。
  freeze_infos.[N].freeze_reason
    string    冻结原因
  freeze_infos.[N].releasable
    boolean    冻结后是否允许租户释放
  availability_zone
    string    云手机实例所在的可用区。如上海一可用区1为cn-east-3a。
  market_info.product_id
    string    产品ID，不超过64个字节。
  market_info.order_id
    string    订单ID，不超过64个字节。
  market_info.charging_mode
    string    计费类型。 prePaid-预付费，即包年包月； postPaid-后付费，即按需付费；
  enterprise_project_id
    string    云手机实例所属企业项目ID。
  tags.[N].key
    string    键。
  tags.[N].value
    string    值。
  data_volume.size
    integer    硬盘大小，单位G。
  data_volume.type
    string    硬盘类型。
  vpc_id
    string    云手机实例所属虚拟私有云（简称VPC）的ID。
  subnet_id
    string    云手机实例所属子网的ID。该取值表示租户创建实例时指定子网的 ID。
  security_group_ids.[N]
    array<string>    云手机实例网卡绑定的安全组信息。
  bandwidths.[N].name
    string    云手机实例的带宽名称。
  bandwidths.[N].id
    string    云手机实例的带宽唯一标识。
  bandwidths.[N].size
    integer    云手机实例的带宽大小。
  bandwidths.[N].charging_mode
    string    带宽计费方式 取值范围： - "bandwidth", 按带宽计费 - "traffic", 按流量计费
  bandwidths.[N].share_type
    string    带宽的共享类型。 共享类型枚举：PER，表示独享。WHOLE，表示共享。
  create_time
    string    创建时间， 时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ。
  update_time
    string    更新时间， 时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "addresses": [
    {
      "private_ip": "192.168.0.62",
      "private_ipv6": "",
      "public_ip": "10.246.175.190"
    }
  ],
  "availability_zone": "xxxxxx",
  "bandwidths": [
    {
      "charging_mode": "bandwidth",
      "id": "6f2cef4c-0000-480d-a494-7fe3dc0334f0",
      "name": "xxxxx",
      "share_type": "PER",
      "size": 300
    }
  ],
  "create_time": "2017-10-10T00:00:00Z",
  "data_volume": {
    "volume_size": 100,
    "volume_type": "GPSSD"
  },
  "enterprise_project_id": "0",
  "freeze_infos": [
    {
      "freeze_reason": "xxxxxx",
      "releasable": true
    }
  ],
  "id": "ad37e9e0-6789-4f0f-9821-688f826459ab",
  "image_id": "63ef2cc4-96c5-4123-b868-8bf9db8f6c81",
  "image_name": "Huawei Cloud Android 14.0.0.1xx 64bit",
  "image_version": "Android 14",
  "keypair_name": "keypair01",
  "market_info": {
    "charging_mode": "prePaid",
    "order_id": "CS1710111105S8IPB",
    "product_id": "00301-25217-0--0"
  },
  "model_name": "aphs1.large.2.aosp",
  "name": "mobile-0049",
  "request_id": "70bb40bef50e4a14b116a5a527fd7432",
  "security_group_ids": [
    "dbf15805-3d59-0000-ad68-8929cf3d493c"
  ],
  "status": "RUNNING",
  "subnet_id": "5784d2fe-fefd-42f0-a7f1-e88454d8bc0f",
  "update_time": "2018-11-12T00:00:00Z",
  "vpc_id": "12021c68-730f-41fa-9884-11c616f4c9ad"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
