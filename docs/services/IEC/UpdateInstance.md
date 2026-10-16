# UpdateInstance

修改边缘实例。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`PUT /v1/cloudservers/{{server_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --server_id
    required    string    path    边缘实例ID。
  --server.description
    optional    string    body    描述， 不能包含“<”，“>”。
  --server.name
    optional    string    body    修改后的边缘实例名称， 只能由中文字符、英文字母、数字及“_”、“-”、“.”组成。
```

## 请求示例

```bash
hcloud IEC UpdateInstance --cli-profile=profileName --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    边缘实例ID。
  name
    string    边缘实例名称。
  status
    string    边缘实例状态。
    取值范围：
    ACTIVE、BUILD、DELETED、ERROR、HARD_REBOOT、MIGRATING、PAUSED、REBOOT、REBUILD、RESIZE、REVERT_RESIZE、SHUTOFF、SHELVED、SHELVED_OFFLOADED、SOFT_DELETED、SUSPENDED、VERIFY_RESIZE
  updated
    string    边缘实例修改时间。
    UTC时间，格式：yyyy-mm-ddTss:ss:ssZ，例如：2021-04-25T03:21:39Z
  hostId
    string    边缘实例所在主机的主机ID。
  addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    MAC地址。
  addresses.{*}.[N].OS-EXT-IPS:port_id
    string    IP地址对应的端口ID。
  addresses.{*}.[N].OS-EXT-IPS:type
    string    IP地址类型。
    
    - fixed：代表私有IP地址。
    - floating：代表浮动IP地址。
  addresses.{*}.[N].addr
    string    IP地址。
  addresses.{*}.[N].version
    string    IP地址版本。
    
    - “4”：代表IPv4。
    - “6”：代表IPv6。
  created
    string    边缘实例创建时间。
    时间格式：yyyy-mm-ddTss:ss:ssZ，例如：2021-04-25T02:46:23Z
  tags.[N]
    array<string>    边缘实例标签。
    主要用来存储边缘业务ID。
  locked
    boolean    边缘实例是否为锁定状态。
    
    - true：锁定
    - false：未锁定
  description
    string    边缘实例的描述信息。
  tenant_id
    string    边缘实例所属租户ID，即项目ID，和project_id表示相同的概念，格式为UUID。
  sys_tags.[N].key
    string    系统标签的Key值。
  sys_tags.[N].value
    string    系统标签的value值。
  flavor.id
    string    边缘实例规格的ID。
  flavor.name
    string    边缘实例规格的名称。
  flavor.disk
    string    边缘实例规格对应要求系统盘大小。
    
    当前未使用该参数，缺省值为0。
  flavor.ram
    string    边缘实例规格对应的内存大小，单位为MB。
  flavor.vcpus
    string    边缘实例规格对应的CPU核数。
  metadata.{*}
    string    边缘实例元数据。
  security_groups.[N].name
    string    安全组名称或者UUID。
  security_groups.[N].id
    string    实例使用安全组规则的ID。
  progress
    integer    边缘实例进度。
  OS-EXT-STS:power_state
    integer    扩展属性，边缘实例电源状态。
  OS-EXT-STS:vm_state
    string    扩展属性，边缘实例当前状态。
  OS-EXT-STS:task_state
    string    边缘实例任务状态。
  OS-DCF:diskConfig
    string    扩展属性， diskConfig的类型。
    
    - MANUAL，镜像空间不会扩展。
    - AUTO，系统盘镜像空间会自动扩展为与flavor大小一致。
  OS-EXT-AZ:availability_zone
    string    扩展属性，边缘实例所在可用区名称。
  OS-SRV-USG:launched_at
    string    边缘实例启动时间。
    时间格式例如：2019-05-22T03:23:59.000000
  OS-SRV-USG:terminated_at
    string    边缘实例删除时间。
    时间格式例如：2019-05-22T03:23:59.000000
  OS-EXT-SRV-ATTR:root_device_name
    string    边缘实例系统盘的设备名称。
  OS-EXT-SRV-ATTR:ramdisk_id
    string    若使用AMI格式镜像，则表示ramdisk image的UUID；否则，留空。
  OS-EXT-SRV-ATTR:kernel_id
    string    若使用AMI格式的镜像，则表示kernel image的UUID；否则，留空。
  OS-EXT-SRV-ATTR:launch_index
    integer    批量创建场景，边缘实例的启动顺序。
  OS-EXT-SRV-ATTR:reservation_id
    string    批量创建场景，边缘实例的预留ID。
  OS-EXT-SRV-ATTR:hostname
    string    边缘实例的主机名。
  OS-EXT-SRV-ATTR:user_data
    string    创建边缘实例时指定的user_data。
  OS-EXT-SRV-ATTR:host
    string    边缘实例所在主机的主机名称。
  OS-EXT-SRV-ATTR:hypervisor_hostname
    string    扩展属性，边缘实例所在虚拟化主机名。
  os-extended-volumes:volumes_attached.[N].id
    string    磁盘ID，格式为UUID。
  os-extended-volumes:volumes_attached.[N].bootIndex
    string    启动标识。
    
    - “0”代表系统盘
    - 非“0”为数据盘。
  os-extended-volumes:volumes_attached.[N].delete_on_termination
    string    删边缘实例时是否一并删除该磁盘。
    
    - true：是
    - false：否
  os-extended-volumes:volumes_attached.[N].device
    string    硬盘挂载盘符，即磁盘挂载点。
  geolocation.id
    string    地理位置信息ID。
  geolocation.area
    string    所在大区。
  geolocation.city
    string    所在城市。
  geolocation.country
    string    所在的国家。
  geolocation.i18n_area
    string    区域的国际化名称。
  geolocation.i18n_city
    string    城市的国际化名称。
  geolocation.i18n_country
    string    国家的国际化名称。
  geolocation.i18n_province
    string    省份的国际化名称。
  geolocation.province
    string    所在省份。
  edgecloud_id
    string    边缘实例所属边缘业务的ID。
  edgecloud_name
    string    边缘实例所属边缘业务的名称
  domain_id
    string    帐号ID。
  key_name
    string    使用的密钥对名称。
  OS-EXT-SRV-ATTR:instance_name
    string    扩展属性，边缘实例别名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "OS-DCF:diskConfig": "MANUAL",
  "OS-EXT-AZ:availability_zone": "",
  "OS-EXT-SRV-ATTR:host": "",
  "OS-EXT-SRV-ATTR:hostname": "iec-zs01-res-ga2n-0001",
  "OS-EXT-SRV-ATTR:hypervisor_hostname": "",
  "OS-EXT-SRV-ATTR:instance_name": "",
  "OS-EXT-SRV-ATTR:kernel_id": "",
  "OS-EXT-SRV-ATTR:launch_index": null,
  "OS-EXT-SRV-ATTR:ramdisk_id": "",
  "OS-EXT-SRV-ATTR:reservation_id": "",
  "OS-EXT-SRV-ATTR:root_device_name": "",
  "OS-EXT-SRV-ATTR:user_data": "",
  "OS-EXT-STS:power_state": null,
  "OS-EXT-STS:task_state": "",
  "OS-EXT-STS:vm_state": "",
  "OS-SRV-USG:launched_at": "",
  "OS-SRV-USG:terminated_at": "",
  "accessIPv4": "",
  "accessIPv6": "",
  "addresses": {
    "4a6d9663-475f-11eb-aa7c-fa16406a65c4": [
      {
        "OS-EXT-IPS-MAC:mac_addr": "",
        "OS-EXT-IPS:port_id": "",
        "OS-EXT-IPS:type": "",
        "addr": "172.16.0.204",
        "version": "4"
      }
    ]
  },
  "config_drive": "",
  "created": "2020-12-29T03:45:56Z",
  "description": "",
  "domain_id": "2b76febbe5d34eac85d26435c1f15809",
  "edgecloud_id": "528cb435-4988-11eb-8603-fa1640aee23e",
  "edgecloud_name": "iec-nazt",
  "enterprise_project_id": "",
  "flavor": {
    "disk": "",
    "id": "kc1.large.2",
    "name": "",
    "ram": "",
    "vcpus": ""
  },
  "geolocation": {
    "area": "south",
    "city": "zhongshan",
    "country": "china",
    "i18n_area": "华南地区",
    "i18n_city": "中山市",
    "i18n_country": "中国",
    "i18n_province": "广东",
    "id": "6813be76-7322-11ea-9ce0-286ed488d287",
    "province": "guangdong"
  },
  "hostId": "11145fe342232beffd5e161599261a4ca047d6b7d138648959fe432b",
  "host_status": "",
  "id": "d10f846a-d7a4-4ee7-9552-19f656d898e6",
  "key_name": "",
  "locked": null,
  "metadata": {
    "EcmResStatus": "",
    "charging_mode": "",
    "eip_type": "",
    "image_name": "",
    "lock_check_endpoint": "",
    "lock_scene": "",
    "lock_source": "",
    "lock_source_id": "",
    "metering.image_id": "",
    "metering.imagetype": "",
    "metering.order_id": "",
    "metering.product_id": "",
    "metering.resourcespeccode": "",
    "os_bit": "",
    "resource_id": "5403ddae-4988-11eb-8603-fa1640aee23e",
    "vpc_id": "4a6d9663-475f-11eb-aa7c-fa16406a65c4"
  },
  "name": "new-instance",
  "origin_server_id": "d10f846a-d7a4-4ee7-9552-19f656d898e6",
  "os-extended-volumes:volumes_attached": null,
  "os:scheduler_hints": {
    "group": null
  },
  "progress": 0,
  "security_groups": null,
  "status": "ACTIVE",
  "sys_tags": null,
  "tags": null,
  "tenant_id": "",
  "updated": "2020-12-29T03:46:26Z",
  "user_id": "dc36c78ad96f42e394f3221bf7c17166"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
