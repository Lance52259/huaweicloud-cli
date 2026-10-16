# ListInstances

查询边缘实例列表。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/cloudservers`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --area
    optional    string    query    边缘实例所在大区。
  --city
    optional    string    query    边缘实例所在城市。
  --edgecloud_id
    optional    string    query    边缘业务ID。
  --limit
    optional    integer    query    查询返回边缘实例列表当前页面的数量。
    每页默认值是25，最多返回1000台边缘实例的信息，如果数据量过大建议设置成100。
  --name
    optional    string    query    查询条件，边缘实例名称。
  --offset
    optional    integer    query    页码。
    当前页面数，默认为0。
    取值大于等于0，取值为0时返回第1页
  --province
    optional    string    query    边缘实例所在省份。
  --site_id
    optional    string    query    站点ID。
  --status
    optional    string    query    边缘实例的状态。
    取值范围：ACTIVE、BUILD、DELETED、ERROR、HARD_REBOOT、MIGRATING、PAUSED、REBOOT、REBUILD、RESIZE、REVERT_RESIZE、SHUTOFF、SHELVED、SHELVED_OFFLOADED、SOFT_DELETED、SUSPENDED、VERIFY_RESIZE。
    
    非上面范围的status字段将返回空列表。
    > 当边缘实例处于中间状态时，查询范围如下：
    - ACTIVE，查询范围：ACTIVE，REBOOT，HARD_REBOOT，REBUILD，MIGRATING
    - SHUTOFF，查询范围：SHUTOFF，RESIZE，REBUILD
    - ERROR，查询范围：ERROR，REBUILD
    - VERIFY_RESIZE，查询范围：VERIFY_RESIZE，REVERT_RESIZE
```

## 请求示例

1. 执行 `hcloud IEC ListInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC ListInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "area": "value",
    "city": "value",
    "edgecloud_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "province": "value",
    "site_id": "value",
    "status": "value"
  }
}
```

```bash
hcloud IEC ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  err_sites.[N]
    array<string>    异常站点。
  count
    integer    边缘实例列表的总数。
  servers.[N].id
    string    边缘实例ID。
  servers.[N].name
    string    边缘实例名称。
  servers.[N].status
    string    边缘实例状态。
    取值范围：
    ACTIVE、BUILD、DELETED、ERROR、HARD_REBOOT、MIGRATING、PAUSED、REBOOT、REBUILD、RESIZE、REVERT_RESIZE、SHUTOFF、SHELVED、SHELVED_OFFLOADED、SOFT_DELETED、SUSPENDED、VERIFY_RESIZE
  servers.[N].updated
    string    边缘实例修改时间。
    UTC时间，格式：yyyy-mm-ddTss:ss:ssZ，例如：2021-04-25T03:21:39Z
  servers.[N].hostId
    string    边缘实例所在主机的主机ID。
  servers.[N].addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    MAC地址。
  servers.[N].addresses.{*}.[N].OS-EXT-IPS:port_id
    string    IP地址对应的端口ID。
  servers.[N].addresses.{*}.[N].OS-EXT-IPS:type
    string    IP地址类型。
    
    - fixed：代表私有IP地址。
    - floating：代表浮动IP地址。
  servers.[N].addresses.{*}.[N].addr
    string    IP地址。
  servers.[N].addresses.{*}.[N].version
    string    IP地址版本。
    
    - “4”：代表IPv4。
    - “6”：代表IPv6。
  servers.[N].created
    string    边缘实例创建时间。
    时间格式：yyyy-mm-ddTss:ss:ssZ，例如：2021-04-25T02:46:23Z
  servers.[N].tags.[N]
    array<string>    边缘实例标签。
    主要用来存储边缘业务ID。
  servers.[N].locked
    boolean    边缘实例是否为锁定状态。
    
    - true：锁定
    - false：未锁定
  servers.[N].description
    string    边缘实例的描述信息。
  servers.[N].tenant_id
    string    边缘实例所属租户ID，即项目ID，和project_id表示相同的概念，格式为UUID。
  servers.[N].sys_tags.[N].key
    string    系统标签的Key值。
  servers.[N].sys_tags.[N].value
    string    系统标签的value值。
  servers.[N].flavor.id
    string    边缘实例规格的ID。
  servers.[N].flavor.name
    string    边缘实例规格的名称。
  servers.[N].flavor.disk
    string    边缘实例规格对应要求系统盘大小。
    
    当前未使用该参数，缺省值为0。
  servers.[N].flavor.ram
    string    边缘实例规格对应的内存大小，单位为MB。
  servers.[N].flavor.vcpus
    string    边缘实例规格对应的CPU核数。
  servers.[N].metadata.{*}
    string    边缘实例元数据。
  servers.[N].security_groups.[N].name
    string    安全组名称或者UUID。
  servers.[N].security_groups.[N].id
    string    实例使用安全组规则的ID。
  servers.[N].progress
    integer    边缘实例进度。
  servers.[N].OS-EXT-STS:power_state
    integer    扩展属性，边缘实例电源状态。
  servers.[N].OS-EXT-STS:vm_state
    string    扩展属性，边缘实例当前状态。
  servers.[N].OS-EXT-STS:task_state
    string    边缘实例任务状态。
  servers.[N].OS-DCF:diskConfig
    string    扩展属性， diskConfig的类型。
    
    - MANUAL，镜像空间不会扩展。
    - AUTO，系统盘镜像空间会自动扩展为与flavor大小一致。
  servers.[N].OS-EXT-AZ:availability_zone
    string    扩展属性，边缘实例所在可用区名称。
  servers.[N].OS-SRV-USG:launched_at
    string    边缘实例启动时间。
    时间格式例如：2019-05-22T03:23:59.000000
  servers.[N].OS-SRV-USG:terminated_at
    string    边缘实例删除时间。
    时间格式例如：2019-05-22T03:23:59.000000
  servers.[N].OS-EXT-SRV-ATTR:root_device_name
    string    边缘实例系统盘的设备名称。
  servers.[N].OS-EXT-SRV-ATTR:ramdisk_id
    string    若使用AMI格式镜像，则表示ramdisk image的UUID；否则，留空。
  servers.[N].OS-EXT-SRV-ATTR:kernel_id
    string    若使用AMI格式的镜像，则表示kernel image的UUID；否则，留空。
  servers.[N].OS-EXT-SRV-ATTR:launch_index
    integer    批量创建场景，边缘实例的启动顺序。
  servers.[N].OS-EXT-SRV-ATTR:reservation_id
    string    批量创建场景，边缘实例的预留ID。
  servers.[N].OS-EXT-SRV-ATTR:hostname
    string    边缘实例的主机名。
  servers.[N].OS-EXT-SRV-ATTR:user_data
    string    创建边缘实例时指定的user_data。
  servers.[N].OS-EXT-SRV-ATTR:host
    string    边缘实例所在主机的主机名称。
  servers.[N].OS-EXT-SRV-ATTR:hypervisor_hostname
    string    扩展属性，边缘实例所在虚拟化主机名。
  servers.[N].os-extended-volumes:volumes_attached.[N].id
    string    磁盘ID，格式为UUID。
  servers.[N].os-extended-volumes:volumes_attached.[N].bootIndex
    string    启动标识。
    
    - “0”代表系统盘
    - 非“0”为数据盘。
  servers.[N].os-extended-volumes:volumes_attached.[N].delete_on_termination
    string    删边缘实例时是否一并删除该磁盘。
    
    - true：是
    - false：否
  servers.[N].os-extended-volumes:volumes_attached.[N].device
    string    硬盘挂载盘符，即磁盘挂载点。
  servers.[N].geolocation.id
    string    地理位置信息ID。
  servers.[N].geolocation.area
    string    所在大区。
  servers.[N].geolocation.city
    string    所在城市。
  servers.[N].geolocation.country
    string    所在的国家。
  servers.[N].geolocation.i18n_area
    string    区域的国际化名称。
  servers.[N].geolocation.i18n_city
    string    城市的国际化名称。
  servers.[N].geolocation.i18n_country
    string    国家的国际化名称。
  servers.[N].geolocation.i18n_province
    string    省份的国际化名称。
  servers.[N].geolocation.province
    string    所在省份。
  servers.[N].edgecloud_id
    string    边缘实例所属边缘业务的ID。
  servers.[N].edgecloud_name
    string    边缘实例所属边缘业务的名称
  servers.[N].domain_id
    string    帐号ID。
  servers.[N].key_name
    string    使用的密钥对名称。
  servers.[N].OS-EXT-SRV-ATTR:instance_name
    string    扩展属性，边缘实例别名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "servers": [
    {
      "OS-DCF:diskConfig": "MANUAL",
      "OS-EXT-AZ:availability_zone": "edgecloud-site3",
      "OS-EXT-SRV-ATTR:host": "11145fe342232beffd5e161599261a4ca047d6b7d138648959fe432b",
      "OS-EXT-SRV-ATTR:hostname": "iec-zs01-res-ga2n-0001",
      "OS-EXT-SRV-ATTR:hypervisor_hostname": "11145fe342232beffd5e161599261a4ca047d6b7d138648959fe432b",
      "OS-EXT-SRV-ATTR:instance_name": "instance-0000afd6",
      "OS-EXT-SRV-ATTR:kernel_id": "",
      "OS-EXT-SRV-ATTR:launch_index": 0,
      "OS-EXT-SRV-ATTR:ramdisk_id": "",
      "OS-EXT-SRV-ATTR:reservation_id": "r-cm8o05kr",
      "OS-EXT-SRV-ATTR:root_device_name": "/dev/vda",
      "OS-EXT-SRV-ATTR:user_data": "IyEvYmluL2Jhc2gKZWNobyAncm9vdDokNiR1RnFESEIkdXV1THhibEIuNjRtMGVWS3lvbzAuUjdhNExuNmYxdDU1dTJZcHViM2ZZVExyUHRhNG5DNUk3RTVtdGtyUFQwMkNMbmtPS1FrTHM4ZmhycUFqcmZISjEnIHwgY2hwYXNzd2QgLWU7",
      "OS-EXT-STS:power_state": 1,
      "OS-EXT-STS:task_state": "",
      "OS-EXT-STS:vm_state": "active",
      "OS-SRV-USG:launched_at": "2020-12-29T03:46:10.000000",
      "OS-SRV-USG:terminated_at": "",
      "accessIPv4": "",
      "accessIPv6": "",
      "addresses": {
        "4a6d9663-475f-11eb-aa7c-fa16406a65c4": [
          {
            "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:4e:dd:c9",
            "OS-EXT-IPS:port_id": "1b1377d5-f74d-478c-9970-68d8b7b6d894",
            "OS-EXT-IPS:type": "fixed",
            "addr": "172.16.0.204",
            "version": "4"
          },
          {
            "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:4e:dd:c9",
            "OS-EXT-IPS:port_id": "1b1377d5-f74d-478c-9970-68d8b7b6d894",
            "OS-EXT-IPS:type": "floating",
            "addr": "188.181.56.44",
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
      "enterprise_project_id": "0",
      "flavor": {
        "disk": "0",
        "id": "kc1.large.2",
        "name": "kc1.large.2",
        "ram": "4096",
        "vcpus": "2"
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
      "host_status": "UP",
      "id": "d10f846a-d7a4-4ee7-9552-19f656d898e6",
      "key_name": "",
      "locked": false,
      "metadata": {
        "EcmResStatus": "",
        "charging_mode": "0",
        "eip_type": "",
        "image_name": "CentOS 7.0 64bit",
        "lock_check_endpoint": "",
        "lock_scene": "",
        "lock_source": "",
        "lock_source_id": "",
        "metering.image_id": "b668b33a-2e82-4750-9104-f993ea0c0dc9",
        "metering.imagetype": "gold",
        "metering.order_id": "",
        "metering.product_id": "",
        "metering.resourcespeccode": "kc1.large.2.linux",
        "os_bit": "64",
        "resource_id": "5403ddae-4988-11eb-8603-fa1640aee23e",
        "vpc_id": "4a6d9663-475f-11eb-aa7c-fa16406a65c4"
      },
      "name": "IEC-ZS01-res-ga2n-0001",
      "origin_server_id": "d10f846a-d7a4-4ee7-9552-19f656d898e6",
      "os-extended-volumes:volumes_attached": [
        {
          "bootIndex": "0",
          "delete_on_termination": "true",
          "device": "/dev/vda",
          "id": "80230eb5-55ef-4d82-aa0a-e0c5bdc1c627"
        }
      ],
      "os:scheduler_hints": {
        "group": null
      },
      "progress": 0,
      "security_groups": [
        {
          "name": "stock_sg_changsha568"
        }
      ],
      "status": "ACTIVE",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "0"
        }
      ],
      "tags": [
        "__type_iec=__type_iec",
        "area=south",
        "province=guangdong",
        "city=zhongshan",
        "operator=chinaunicom",
        "edgecloud=528cb435-4988-11eb-8603-fa1640aee23e",
        "resourceID=5403ddae-4988-11eb-8603-fa1640aee23e"
      ],
      "tenant_id": "",
      "updated": "2020-12-29T03:46:26Z",
      "user_id": "dc36c78ad96f42e394f3221bf7c17166"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
