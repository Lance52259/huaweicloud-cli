# CreateScalingConfig

创建弹性伸缩配置。伸缩配置是伸缩组内实例（弹性云服务器云主机）的模板，定义了伸缩组内待添加的实例的规格数据。伸缩配置与伸缩组是解耦的，同一伸缩配置可以被多个伸缩组使用。默认最多可以创建100个伸缩配置。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`POST /autoscaling-api/v1/{{project_id}}/scaling_configuration`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_config.cpu_options.hw_cpu_threads
    optional    integer    body    是否关闭实例超线程，1是关闭，2是开启
  --instance_config.dedicated_host_id
    optional    string    body    专属主机的ID。 说明：该字段仅在tenancy为dedicated时生效；如果指定该字段，云服务器将被创建到指定的专属主机上；如果不指定该字段，此时系统会将云服务器创建在符合规格的专属主机中剩余内存最大的那一台上，以使各专属主机尽量均衡负载。
  --instance_config.disk.[N].data_disk_image_id
    optional    string    body    云服务器的数据盘可指定从数据盘镜像导出，需要指定数据盘镜像ID。
  --instance_config.disk.[N].dedicated_storage_id
    optional    string    body    云服务器的磁盘可指定创建在用户的专属存储中，需要指定专属存储ID。说明：同一个伸缩配置中的磁盘需统一指定或统一不指定专属存储，不支持混用；当指定专属存储时，所有专属存储需要属于同一个可用分区，且每个磁盘选择的专属存储支持的磁盘类型都需要和参数volume_type保持一致。
  --instance_config.disk.[N].disk_type
    optional    string    body    系统盘还是数据盘，DATA表示为数据盘，SYS表示为系统盘。
    说明：
    系统盘不支持加密。
  --instance_config.disk.[N].iops
    optional    integer    body    为云硬盘配置iops。当“volume_type”设置为GPSSD2、ESSD2类型的云硬盘时，该参数必填，其他类型无需设置。
  --instance_config.disk.[N].metadata.__system__cmkid
    optional    string    body    用户主密钥ID，是metadata中的表示加密功能的字段，与__system__encrypted配合使用。说明：- 系统盘不支持加密。- 请参考[查询密钥列表](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=KMS&api=ListKeys&version=v2)，通过HTTPS请求获取密钥ID。
  --instance_config.disk.[N].metadata.__system__encrypted
    optional    string    body    metadata中的表示加密功能的字段，0代表不加密，1代表加密。  该字段不存在时，云硬盘默认为不加密。
    说明：
    系统盘不支持加密。
  --instance_config.disk.[N].size
    optional    integer    body    磁盘大小，容量单位为GB。系统盘输入大小范围为1~1024，且不小于镜像中系统盘的最小(min_disk属性)值。数据盘输入大小范围为10~32768。
  --instance_config.disk.[N].snapshot_id
    optional    string    body    当选择使用整机镜像时，云服务器的系统盘及数据盘将通过整机备份恢复，需要指定磁盘备份的快照ID。说明：磁盘备份的快照ID可通过镜像的整机备份ID在CSBS查询备份详情获得；一个伸缩配置中的每一个disk需要通过snapshot_id和整机备份中的磁盘备份一一对应。
  --instance_config.disk.[N].throughput
    optional    integer    body    为云硬盘配置吞吐量，单位是MiB/s。当“volume_type”设置为GPSSD2类型的云硬盘时必填，其他类型不能设置。
  --instance_config.disk.[N].volume_type
    optional    string    body    云服务器系统盘对应的磁盘类型，需要与系统所提供的磁盘类型相匹配。SATA：普通IO磁盘类型。SAS：高IO磁盘类型。SSD：超高IO磁盘类型。GPSSD：通用型SSD磁盘类型。co-p1：高IO (性能优化Ⅰ型)uh-l1：超高IO (时延优化)GPSSD2: 通用型SSD V2云硬盘ESSD2: 极速型SSD V2云硬盘当指定的云硬盘类型在avaliability_zone内不存在时，则创建云硬盘失败。说明：对于HANA云服务器、HL1型云服务器、HL2型云服务器，需使用co-p1和uh-l1两种磁盘类型。对于其他类型的云服务器，不能使用co-p1和uh-l1两种磁盘类型。了解不同磁盘类型的详细信息，请参见[磁盘类型及性能介绍](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
  --instance_config.flavorRef
    optional    string    body    云服务器的规格ID。最多支持选择10个规格，多个规格ID以逗号分隔。云服务器的ID通过查询弹性云服务器规格详情和扩展信息列表接口获取，详情请参考 [查询云服务器规格详情和扩展信息列表](https://support.huaweicloud.com/api-ecs/zh-cn_topic_0020212656.html)。
  --instance_config.imageRef
    optional    string    body    镜像ID，同image_id，指定创建实例时选择的镜像资源。通过查询镜像服务镜像列表接口获取，请参考[查询镜像列表](https://support.huaweicloud.com/api-ims/ims_03_0602.html)。
  --instance_config.instance_id
    optional    string    body    云服务器ID，当使用已存在的云服务器的规格为模板创建弹性伸缩配置时传入该字段，此时flavorRef、imageRef、disk、security_groups、tenancy和dedicated_host_id字段不生效。当不传入instance_id字段时flavorRef、imageRef、disk字段为必选。
  --instance_config.key_name
    optional    string    body    登录云服务器的SSH密钥名称。获取密钥对方式请参考[创建及导入SSH密钥对](https://support.huaweicloud.com/api-dew/CreateKeypair.html)。说明：当key_name与user_data同时指定时，user_data只做用户数据注入。
  --instance_config.market_type
    optional    string    body    云服务器的计费模式，可以选择竞价计费或按需计费，取值如下：按需计费：不指定该字段。竞价计费：spot
  --instance_config.metadata.admin_pass
    optional    string    body    如果需要使用密码方式登录云服务器，可使用adminPass字段指定云服务器管理员帐户初始登录密码。其中，Linux管理员帐户为root，Windows管理员帐户为Administrator。密码复杂度要求：- 长度为8-26位。- 密码至少必须包含大写字母、小写字母、数字和特殊字符（!@$%^-_=+[{}]:,./?）中的三种。- 密码不能包含用户名或用户名的逆序。- Windows系统密码不能包含用户名或用户名的逆序，不能包含用户名中超过两个连续字符的部分。
  --instance_config.multi_flavor_priority_policy
    optional    string    body    使用伸缩配置创建云主机的时候，多规格使用的优先级策略。PICK_FIRST（默认）：选择优先，虚拟机扩容时规格的选择按照flavorRef列表的顺序进行优先级排序。COST_FIRST：成本优化，虚拟机扩容时规格的选择按照价格最优原则进行优先级排序。
  --instance_config.personality.[N].content
    optional    string    body    注入文件内容。该值应指定为注入文件的内容进行base64格式编码后的信息。
  --instance_config.personality.[N].path
    optional    string    body    注入文件路径信息。Linux系统请输入注入文件保存路径，例如 “/etc/foo.txt”。Windows系统注入文件自动保存在C盘根目录，只需要输入保存文件名，例如 “foo”，文件名只能包含字母（a~zA~Z）和数字（0~9）。
  --instance_config.public_ip.eip.bandwidth.charging_mode
    optional    string    body    带宽的计费类型。字段值为“bandwidth”，表示按带宽计费。字段值为“traffic”，表示按流量计费。字段为其它值，会导致创建云服务器失败。如果share_type是PER，该参数为必选项。如果share_type是WHOLE，会忽略该参数。
  --instance_config.public_ip.eip.bandwidth.id
    optional    string    body    带宽ID，使用共享型带宽时，可以选择之前创建的共享带宽来创建弹性IP。如果share_type是PER，会忽略该参数。如果share_type是WHOLE，该参数为必选项。
  --instance_config.public_ip.eip.bandwidth.share_type
    optional    string    body    带宽的共享类型。共享类型枚举：PER：独享型。WHOLE：共享型。
  --instance_config.public_ip.eip.bandwidth.size
    optional    integer    body    带宽（Mbit/s），按带宽分配取值范围为[1,2000]，按流量分配取值范围为[1,300]。
    
    说明：
    - 若share_type是PER，该参数为必选项。若share_type是WHOLE，会忽略该参数。
    - 具体范围以各区域配置为准，请参见控制台对应页面显示。
    - 创建带宽时的最小单位会根据带宽取值范围不同存在差异。
    - 小于等于300Mbit/s：默认最小单位为1Mbit/s。
    - 300Mbit/s~1000Mbit/s：默认最小单位为50Mbit/s。
    - 大于1000Mbit/s：默认最小单位为500Mbit/s。
  --instance_config.public_ip.eip.ip_type
    optional    string    body    弹性IP地址类型。类型枚举值：5_bgp：全动态BGP;5_sbgp：静态BGP;5_telcom：中国电信;5_union：中国联通;详情请参见《虚拟私有云接口参考》“申请弹性公网IP”章节的“publicip”字段说明。
  --instance_config.security_groups.[N].id
    optional    string    body    安全组ID
  --instance_config.server_group_id
    optional    string    body    云服务器组ID。
  --instance_config.tag_transmission_policy
    optional    string    body    标签传递策略，OVERRIDE表示扩容时使用伸缩配置标签，SUPPRESS表示扩容时使用伸缩组标签，默认SUPPRESS
  --instance_config.tags.[N].key
    optional    string    body    资源标签键。最大长度36个unicode字符。key不能为空。（搜索时不对此参数做校验）。最多为10个，不能为空或者空字符串。且不能重复。
  --instance_config.tags.[N].value
    optional    string    body    资源标签值列表，每个值最大长度43个unicode字符，每个key下最多为10个，同一个key中values不能重复。
    
    “*”为系统保留字符，如果value是以“*”开头表示按照“*”后面的值全模糊匹配。不能只传入“*”。
    如果values为空列表但不可缺省，则表示any_value（查询任意value）。value之间为或的关系。
  --instance_config.tenancy
    optional    string    body    在专属主机上创建弹性云服务器。参数取值为dedicated。
  --instance_config.user_data
    optional    string    body    cloud-init用户数据。支持注入文本、文本文件或gzip文件。文件内容需要进行base64格式编码，注入内容（编码之前的内容）最大为32KB。说明：当key_name没有指定时，user_data注入的数据默认为云服务器root账号的登录密码。创建密码方式鉴权的Linux弹性云服务器时为必填项，为root用户注入自定义初始化密码。
  --scaling_configuration_name
    optional    string    body    伸缩配置名称(1-64个字符)，只能包含中文、字母、数字、下划线或中划线。
  --source_scaling_configuration_id
    optional    string    body    源伸缩配置ID，通过该ID查询已有伸缩配置信息与instance_config中参数进行结合，创建新的伸缩配置。
    说明：
    	- 若传入instance_config中的instance_id，则优先使用instance_id相关实例配置创建新的伸缩配置，source_scaling_configuration_id参数不生效。
    	- 若未传入instance_config中的instance_id，则使用source_scaling_configuration_id与instance_config中的参数相结合创建伸缩配置。
            - 若instance_config中的参数值为null，则创建新伸缩配置时该字段不产生修改。
            - 若instance_config中的参数值不为null，则创建新伸缩配置时该字段将覆盖原有值，其中值为空时，该字段会被清空。
    	- 若不指定source_scaling_configuration_id创建伸缩配置，则scaling_configuration_name和instance_config为必选。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AS CreateScalingConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS CreateScalingConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instance_config": {
      "cpu_options": {
        "hw_cpu_threads": 0
      },
      "dedicated_host_id": "string",
      "disk": [
        {
          "data_disk_image_id": "string",
          "dedicated_storage_id": "string",
          "disk_type": "SYS",
          "iops": 0,
          "metadata": {
            "__system__cmkid": "string",
            "__system__encrypted": "string"
          },
          "size": 0,
          "snapshot_id": "string",
          "throughput": 0,
          "volume_type": "SATA"
        }
      ],
      "flavorRef": "string",
      "imageRef": "string",
      "instance_id": "string",
      "key_name": "string",
      "market_type": "spot",
      "metadata": {
        "admin_pass": "string"
      },
      "multi_flavor_priority_policy": "PICK_FIRST",
      "personality": [
        {
          "content": "string",
          "path": "string"
        }
      ],
      "public_ip": {
        "eip": {
          "bandwidth": {
            "charging_mode": "bandwidth",
            "id": "string",
            "share_type": "PER",
            "size": 0
          },
          "ip_type": "5_bgp"
        }
      },
      "security_groups": [
        {
          "id": "6c22a6c0-b5d2-4a84-ac56-51090dcc33be"
        }
      ],
      "server_group_id": "string",
      "tag_transmission_policy": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "tenancy": "dedicated",
      "user_data": "string"
    },
    "scaling_configuration_name": "as-config-tlzq",
    "source_scaling_configuration_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AS CreateScalingConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  scaling_configuration_id
    string    伸缩配置ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "scaling_configuration_id": "f8327883-6a07-4497-9a61-68c03e8e72a2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
