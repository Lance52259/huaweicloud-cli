# NovaCreateServers

创建一台弹性云服务器。

弹性云服务器创建完成后，如需开启自动恢复功能，可以调用配置云服务器自动恢复的接口，具体使用请参见管理云服务器自动恢复动作。

该接口在云服务器创建失败后不支持自动回滚。若需要自动回滚能力，可以调用POST /v1/{project_id}/cloudservers接口，具体使用请参见创建云服务器（按需）。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v2.1/{{project_id}}/servers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --OpenStack-API-Version
    optional    string    header    微版本头
  --server.flavorRef
    required    string    body    规格ID或URL。
  --server.name
    required    string    body    弹性云服务器名称，长度大于0小于256字节。
    
    > 说明：
    > 
    > 云服务器内部主机名(hostname)命名规则遵循 [RFC 952](https://tools.ietf.org/html/rfc952)和[RFC 1123](https://tools.ietf.org/html/rfc1123)命名规范，建议使用a-zA-z或0-9以及中划线"-"组成的名称命名，"_"将在弹性云服务器内部默认转化为"-"。
  --os:scheduler_hints.build_near_host_ip
    optional    string    body    将弹性云服务器scheduler到指定网段的host上，host IP地址。
    
     当前不支持该功能。
  --os:scheduler_hints.cidr
    optional    string    body    将弹性云服务器scheduler到指定网段的host上，host网段的cidr。
    
     当前不支持该功能。
  --os:scheduler_hints.dedicated_host_id
    optional    string    body    专属主机ID。
    此属性仅在tenancy值为dedicated时有效。
    不指定此属性，系统将自动分配租户可自动放置弹性云服务器的专属主机。
    创建与查询此值均有效。
  --os:scheduler_hints.different_host.[N]
    optional    array<string>    body    与指定弹性云服务器满足反亲和性。 
    
    当前不支持该功能。
  --os:scheduler_hints.group
    optional    string    body    反亲和性组信息。
    
    UUID格式。
  --os:scheduler_hints.same_host.[N]
    optional    array<string>    body    与指定的弹性云服务器满足亲和性。
    
     当前不支持该功能。
  --os:scheduler_hints.tenancy
    optional    string    body    在专属主机或共享池中创建弹性云服务器。默认为在共享池创建。
    值为： shared 或dedicated。
    shared：表示共享池。
    dedicated:表示专属主机。
    创建与查询此值均有效。
  --server.OS-DCF:diskConfig
    optional    string    body    diskConfig的方式，取值为AUTO、MANUAL。
    
    - MANUAL，镜像空间不会扩展。
    - AUTO，系统盘镜像空间会自动扩展为与flavor大小一致。
    
    当前不支持该功能。
  --server.adminPass
    optional    string    body    如果需要使用密码方式登录云服务器，可使用adminPass字段指定云服务器管理员帐户初始登录密码。其中，Linux管理员帐户为root，Windows管理员帐户为Administrator。
  --server.auto_terminate_time
    optional    string    body    弹性云服务器自动删除时间。
    
    时间格式例如：2020-01-19T03:30:52Z
  --server.availability_zone
    optional    string    body    扩展属性，指定弹性云服务器所在的AZ。
    
    创建弹性云服务器时需要填入该参数。
  --server.block_device_mapping_v2.[N].boot_index
    optional    string    body    启动标识，“0”代表启动盘，“-1“代表非启动盘。
    
    > 说明：
    > 
    > 当卷设备的源头类型全为volume时，boot_index的值有一个为0。
  --server.block_device_mapping_v2.[N].delete_on_termination
    optional    boolean    body    删除弹性云服务器时，是否删除卷，默认值false。
    
    true：删除弹性云服务器时，删除卷
    
    false：删除弹性云服务器时，不删除卷
  --server.block_device_mapping_v2.[N].destination_type
    optional    string    body    卷设备的目标类型，当前仅支持volume类型。
    
    - volume：卷。
    - local：本地文件，当前不支持该类型。
  --server.block_device_mapping_v2.[N].device_name
    optional    string    body    卷设备名称。
    
    > 说明：
    > 
    > 该字段已经废弃。
    > 
    > 用户指定的device_name不会生效，系统会默认生成一个device_name。
  --server.block_device_mapping_v2.[N].guest_format
    optional    string    body    local文件系统格式，例如：swap, ext4。
    
    当前不支持该功能。
  --server.block_device_mapping_v2.[N].source_type
    optional    string    body    卷设备的源头类型，当前只支持volume、image、snapshot、blank类型。
    
    当使用卷创建云服务器时，source_type设置为volume；当使用镜像创建云服务器时，source_type设置为image；当使用快照创建云服务器时，source_type设置为snapshot；当创建空数据卷时，source_type设置为blank。
    
    - 说明：
    - 
    - 当卷设备的源头类型为snapshot时，且boot_index为0，则该快照对应的云硬盘必须为系统盘。
  --server.block_device_mapping_v2.[N].uuid
    optional    string    body    当source_type值是volume时，uuid为卷的uuid；
    
    当source_type值是snapshot时，uuid为快照的uuid；
    
    当source_type值是image时，uuid为镜像的uuid；
  --server.block_device_mapping_v2.[N].volume_size
    optional    integer    body    卷大小，整数，在source_type是image或blank，destination_type是volume的时候必选。
    
    单位为GB。
  --server.block_device_mapping_v2.[N].volume_type
    optional    string    body    卷类型，在source_type是image，destination_type是volume时建议填写。
    
    卷类型取值范围请参考 EVS 服务 [磁盘类型介绍](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
  --server.config_drive
    optional    string    body    扩展属性，开启后在弹性云服务器创建时挂载config_drive向弹性云服务器内部传递信息。
    
    当前不支持该功能。
  --server.description
    optional    string    body    扩展属性，表示弹性云服务器描述信息，默认为空字符串。
    
    - 长度最多允许85个字符。
    - 不能包含“<” 和 “>”等特殊符号。
    
    > 说明：
    > 
    > 
    > - V2.1接口支持该字段，此时，需在请求Header中增加一组Key-Value值。其中，Key固定为“X-OpenStack-Nova-API-Version” ，Value为微版本号，当Value的值为2.19时，支持使用该字段。
  --server.imageRef
    optional    string    body    镜像ID或者镜像资源的URL。
    
    - 镜像ID示例：3b8d6fef-af77-42ab-b8b7-5a7f0f0af8f2
    - 镜像URL示例：http://glance.openstack.example.com/images/3b8d6fef-af77-42ab-b8b7-5a7f0f0af8f2
    - 指定卷作为系统卷创弹性云服务器时，不需填写该参数；非卷创建弹性云服务器时需填写有效的UUID参数，否则API将返回400错误。
    
    > 说明：
    > - 对于部分规格的弹性云服务器，不能支持公有云平台提供的所有公共镜像。具体规格的镜像支持列表，请登录管理控制台，以“创建弹性云服务器”页面系统自动过滤的镜像信息为准，并在镜像服务页面查询镜像ID。
    > - 如果创建失败，请尝试修改参数配置。
  --server.key_name
    optional    string    body    扩展属性，指定keypair的名称。
  --server.max_count
    optional    integer    body    表示创建弹性云服务器最大数量。
    
    默认值与min_count的取值一致。
    
    约束：
    
    参数max_count的取值必须大于参数min_count的取值。
    
    当min_count、max_count同时设置时，创弹性云服务器的数量取决于服务器的资源情况。根据资源情况，在min_count至max_count的取值范围内创建最大数量的弹性云服务器。
    
    - 说明：
    - 
    - 指定镜像创建弹性云服务器时，支持使用该字段。
  --server.metadata.{*}
    optional    string    body    用户自定义字段键值对。
    
    > - key的长度大于0小于256字节
    > - value的长度大于等于0小于256字节
    
    
    系统预留字段
    
    1. admin_pass：弹性云服务器密码
     	
        Windows弹性云服务器Administrator用户的密码。
        > 说明：
        > 创建密码方式鉴权的Windows弹性云服务器时为必选字段。
  --server.min_count
    optional    integer    body    扩展属性，表示创建弹性云服务器最小数量。
    
    默认值为1。
    
    > 说明：
    > 
    > 指定镜像创建弹性云服务器时，支持使用该字段。
  --server.networks.[N].fixed_ip
    optional    string    body    指定的IP地址。网络的三个参数（port、uuid和fixed_ip）中，port优先级最高；指定fixed_ip时必须指明uuid。
  --server.networks.[N].port
    optional    string    body    网络port uuid。
    
    没有指定网络uuid时必须指定。
  --server.networks.[N].uuid
    optional    string    body    网络uuid。
    
    没有指定网络port时必须指定。
  --server.return_reservation_id
    optional    boolean    body    扩展属性，是否支持返回批量创建弹性云服务器的reservation_id。通过返回的reservation_id，可以过滤查询到本次创建的弹性云服务器。
    
    - true，返回reservation_id。
    - false，返回弹性云服务器信息。
    
    > 说明：
    > 
    > 批量创建弹性云服务器时，支持使用该字段。
  --server.security_groups.[N].name
    optional    string    body    安全组名称或者uuid。
  --server.user_data
    optional    string    body    扩展属性，字符串长度小于65535，且必须是base64加密的。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ECS NovaCreateServers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaCreateServers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "os:scheduler_hints": {
      "build_near_host_ip": "string",
      "cidr": "string",
      "dedicated_host_id": "string",
      "different_host": [
        {}
      ],
      "group": "string",
      "same_host": [
        {}
      ],
      "tenancy": "string"
    },
    "server": {
      "OS-DCF:diskConfig": "MANUAL",
      "adminPass": "1qazXSW@",
      "auto_terminate_time": "2020-01-19T03:30:52Z",
      "availability_zone": "az1.dc1",
      "block_device_mapping_v2": [
        {
          "boot_index": "0",
          "delete_on_termination": false,
          "destination_type": "volume",
          "device_name": "/dev/sda",
          "guest_format": "string",
          "source_type": "volume",
          "uuid": "b023fe17-11db-4efb-b800-78882a0e394b",
          "volume_size": 40,
          "volume_type": "SSD"
        }
      ],
      "config_drive": "string",
      "description": "test server",
      "flavorRef": "c1.2xlarge",
      "imageRef": "3b8d6fef-af77-42ab-b8b7-5a7f0f0af8f2",
      "key_name": "test",
      "max_count": 1,
      "metadata": {
        "{*}": "value"
      },
      "min_count": 1,
      "name": "test-server",
      "networks": [
        {
          "fixed_ip": "10.20.30.137",
          "port": "fd40e6f8-942d-4b4e-a7ae-465287b02a2c",
          "uuid": "fd40e6f8-942d-4b4e-a7ae-465287b02a2c"
        }
      ],
      "return_reservation_id": false,
      "security_groups": [
        {
          "name": "name_xx5_sg"
        }
      ],
      "user_data": "ICAgICAgDQoiQSBjbG91ZCBkb2VzIG5vdCBrbm93IHdoeSBpdCBtb"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ECS NovaCreateServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  server.id
    string    弹性云服务器uuid。
  server.links.[N].href
    string    相应资源的链接。
  server.links.[N].rel
    string    有三种取值。self：自助链接包含版本链接的资源。立即链接后使用这些链接。bookmark：书签链接提供了一个永久资源的永久链接，该链接适合于长期存储。alternate：备用链接可以包含资源的替换表示形式。例如，OpenStack计算映像可能在OpenStack映像服务中有一个替代表示。
  server.security_groups.[N].name
    string    安全组名称或者uuid。
  server.OS-DCF:diskConfig
    string    diskConfig方式。
    
    - MANUAL，镜像空间不会扩展。
    - AUTO，系统盘镜像空间会自动扩展为与flavor大小一致。
  server.reservation_id
    string    通过返回的reservation_id，可以过滤查询到本次创建的弹性云服务器。
    
    > 说明：
    > 
    > 批量创建弹性云服务器时，支持使用该字段。
  server.adminPass
    string    Windows弹性云服务器Administrator用户的密码。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "server": {
    "OS-DCF:diskConfig": " MANUAL",
    "adminPass": "name_xx1",
    "id": "567c1557-0eca-422c-bfce-149d6b8f1bb8",
    "links": [
      {
        "href": "http://192.168.82.230:8774/v2/dc4059e8e7994f2498b514ca04cdaf44/servers/567c1557-0eca-422c-bfce-149d6b8f1bb8",
        "rel": "self"
      },
      {
        "href": "http://192.168.82.230:8774/dc4059e8e7994f2498b514ca04cdaf44/servers/567c1557-0eca-422c-bfce-149d6b8f1bb8",
        "rel": "bookmark"
      }
    ],
    "security_groups": [
      {
        "name": "name_xx5_sg"
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
