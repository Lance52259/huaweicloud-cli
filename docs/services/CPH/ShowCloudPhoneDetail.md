# ShowCloudPhoneDetail

查询云手机的详细信息。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-phone/phones/{{phone_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --phone_id
    required    string    path    云手机id。
```

## 请求示例

```bash
hcloud CPH ShowCloudPhoneDetail --cli-profile=profileName --project_id=value --phone_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID，不超过32个字节。
  phone_name
    string    云手机名称，不超过65个字符。
  server_id
    string    云手机服务器ID，不超过32个字节。
  phone_id
    string    云手机的唯一标识，不超过32个字节。
  image_id
    string    云手机镜像ID，不超过32个字节。
  image_version
    string    镜像版本。
  vnc_enable
    string    云手机是否开启VNC服务（过期）
    - true：开启
    - false：关闭
  phone_model_name
    string    云手机规格名称，不超过64个字节。
  status
    integer    云手机状态。
    - 1：创建中
    - 2：运行中
    - 3：重置中
    - 4：重启中
    - 6：冻结
    - 7：正在关机
    - 8：已关机
    - -5：重置失败
    - -6：重启失败
    - -7：手机异常
    - -8：创建失败
    - -9：关机失败
  access_infos.[N].type
    string    自定义端口类型，不超过16个字节。
  access_infos.[N].device_ip
    string    云手机IP（过期）。
  access_infos.[N].phone_ip
    string    云手机IP。
  access_infos.[N].listen_port
    integer    服务监听端口。
  access_infos.[N].access_ip
    string    云手机服务器的访问IP（过期）。
  access_infos.[N].public_ip
    string    云手机服务器的公网IP，如果端口设置了非公网访问，该字段返回空字符串。
  access_infos.[N].intranet_ip
    string    云手机服务器的内网IP（过期）。
  access_infos.[N].server_ip
    string    云手机服务器的内网IP。
  access_infos.[N].access_port
    integer    服务映射到公网的访问端口。
  access_infos.[N].phone_ipv6
    string    云手机IPv6 IP，新增字段。
  access_infos.[N].server_ipv6
    string    云手机服务器IPv6 IP，新增字段。
  property
    string    云手机属性字符串，不超过2048个字节。
  custom_property.{*}
    string    云手机用户自定义属性键值对列表。
  metadata.order_id
    string    订单ID，不超过64个字节。
  metadata.product_id
    string    产品ID，不超过64个字节。
  phone_data_volume.volume_type
    string    云手机数据盘类型。
  phone_data_volume.volume_size
    integer    云手机数据盘大小。
  imei
    string    imei码。
  type
    integer    云手机类型。
    - 0：普通云手机
  traffic_type
    string    手机路由类型。
    - direct：默认路由
    - routing：路由到编码容器
  volume_mode
    integer    手机物理磁盘是否独立。
    - 0：不独立
    - 1：独立
  availability_zone
    string    云手机服务器所在的可用区。[如上海一可用区1为cn-east-3a。](tag:hws,hws_hk,cmcc,ctc)
  has_encrypt
    boolean    当前手机是否开启文件级加密。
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
  "access_infos": [
    {
      "access_ip": "213.32.43.210",
      "access_port": 14308,
      "device_ip": "10.237.0.61",
      "intranet_ip": "172.31.0.123",
      "listen_port": 38080,
      "phone_ip": "10.237.0.61",
      "phone_ipv6": "fd00::aed:3d",
      "public_ip": "213.32.43.210",
      "server_ip": "172.31.0.123",
      "server_ipv6": "2001:db8:a583:b62:e5ea:4a6b:de7b:f97d",
      "type": "server1"
    },
    {
      "access_ip": "213.32.43.210",
      "access_port": 14328,
      "device_ip": "10.237.0.61",
      "intranet_ip": "172.31.0.123",
      "listen_port": 38081,
      "phone_ip": "10.237.0.61",
      "phone_ipv6": "fd00::aed:3d",
      "public_ip": "213.32.43.210",
      "server_ip": "172.31.0.123",
      "server_ipv6": "2001:db8:a583:b62:e5ea:4a6b:de7b:f97d",
      "type": "server2"
    }
  ],
  "availability_zone": "xxxxxx",
  "create_time": "2017-10-10T00:00:00Z",
  "custom_property": {
    "custom.prop.key1": "value1",
    "custom.prop.key2": "value2"
  },
  "image_id": "88b8449b896f3a4f0ad57222dd91909",
  "image_version": "AOSP 7.0",
  "imei": 869287243397729,
  "metadata": {
    "order_id": "CS1710111105S8IPB",
    "product_id": "00301-25217-0--0"
  },
  "phone_data_volume": {
    "volume_size": 10,
    "volume_type": "GPSSD"
  },
  "phone_id": "1564567b8bab40f34711234cb80d8574",
  "phone_model_name": "aphs1.large.2.aosp",
  "phone_name": "mobile-0049",
  "property": "{\"sys.prop.writephonenum\":\"13666666666\",\"sys.prop.writeimsi\":\"460021624617113\",\"sys.prop.writewifissid\":\"test_wifi\"}",
  "request_id": "70bb40bef50e4a14b116a5a527fd7432",
  "server_id": "88b8449b896f3a4f0ad57222dd91909",
  "status": 2,
  "traffic_type": "direct",
  "type": 0,
  "update_time": "2018-11-12T00:00:00Z",
  "volume_mode": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
