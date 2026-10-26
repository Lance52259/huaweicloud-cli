# ShowScalingConfig

根据伸缩配置ID查询一个弹性伸缩配置的详细信息。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`GET /autoscaling-api/v1/{{project_id}}/scaling_configuration/{{scaling_configuration_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_configuration_id
    required    string    path    伸缩配置ID，查询唯一配置。
```

## 请求示例

```bash
hcloud AS ShowScalingConfig --cli-profile=profileName --project_id=value --scaling_configuration_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  scaling_configuration.scaling_configuration_id
    string    伸缩配置ID，全局唯一。
  scaling_configuration.tenant
    string    租户ID。
  scaling_configuration.scaling_configuration_name
    string    伸缩配置名称。
  scaling_configuration.instance_config.flavorRef
    string    云服务器的规格ID。
  scaling_configuration.instance_config.imageRef
    string    镜像ID，同image_id。
  scaling_configuration.instance_config.disk.[N].size
    integer    磁盘大小，容量单位为GB。
  scaling_configuration.instance_config.disk.[N].volume_type
    string    磁盘类型。
  scaling_configuration.instance_config.disk.[N].disk_type
    string    系统盘还是数据盘，DATA表示为数据盘，SYS表示为系统盘。
  scaling_configuration.instance_config.disk.[N].dedicated_storage_id
    string    磁盘所属的专属存储ID。
  scaling_configuration.instance_config.disk.[N].data_disk_image_id
    string    导入数据盘的数据盘镜像ID。
  scaling_configuration.instance_config.disk.[N].snapshot_id
    string    磁盘备份的快照ID。
  scaling_configuration.instance_config.disk.[N].metadata.__system__encrypted
    string    metadata中的表示加密功能的字段，0代表不加密，1代表加密。  该字段不存在时，云硬盘默认为不加密。
    说明：
    系统盘不支持加密。
  scaling_configuration.instance_config.disk.[N].metadata.__system__cmkid
    string    用户主密钥ID，是metadata中的表示加密功能的字段，与__system__encrypted配合使用。说明：- 系统盘不支持加密。- 请参考[查询密钥列表](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=KMS&api=ListKeys&version=v2)，通过HTTPS请求获取密钥ID。
  scaling_configuration.instance_config.disk.[N].iops
    integer    云硬盘iops
  scaling_configuration.instance_config.disk.[N].throughput
    integer    云硬盘吞吐量
  scaling_configuration.instance_config.key_name
    string    登录云服务器的SSH密钥名称。
  scaling_configuration.instance_config.key_fingerprint
    string    登录云服务器的SSH密钥指纹。
  scaling_configuration.instance_config.instance_name
    string    该参数为预留字段。
  scaling_configuration.instance_config.instance_id
    string    该参数为预留字段。
  scaling_configuration.instance_config.adminPass
    string    登录云服务器的密码，非明文回显。
  scaling_configuration.instance_config.personality.[N].path
    string    注入文件路径信息。
  scaling_configuration.instance_config.personality.[N].content
    string    注入文件内容，base64格式编码。
  scaling_configuration.instance_config.public_ip.eip.ip_type
    string    IP地址类型。
  scaling_configuration.instance_config.public_ip.eip.bandwidth.size
    integer    带宽（Mbit/s）。
  scaling_configuration.instance_config.public_ip.eip.bandwidth.share_type
    string    带宽的共享类型。共享类型枚举：PER，表示独享。目前只支持独享。
  scaling_configuration.instance_config.public_ip.eip.bandwidth.charging_mode
    string    带宽的计费类型。字段值为“bandwidth”，表示按带宽计费。字段值为“traffic”，表示按流量计费。
  scaling_configuration.instance_config.public_ip.eip.bandwidth.id
    string    带宽ID，创建WHOLE类型带宽的弹性IP时指定的共享带宽。
  scaling_configuration.instance_config.user_data
    string    cloud-init用户数据，base64格式编码。
  scaling_configuration.instance_config.metadata.admin_pass
    string    如果需要使用密码方式登录云服务器，可使用adminPass字段指定云服务器管理员帐户初始登录密码。其中，Linux管理员帐户为root，Windows管理员帐户为Administrator。密码复杂度要求：- 长度为8-26位。- 密码至少必须包含大写字母、小写字母、数字和特殊字符（!@$%^-_=+[{}]:,./?）中的三种。- 密码不能包含用户名或用户名的逆序。- Windows系统密码不能包含用户名或用户名的逆序，不能包含用户名中超过两个连续字符的部分。
  scaling_configuration.instance_config.security_groups.[N].id
    string    安全组ID
  scaling_configuration.instance_config.server_group_id
    string    云服务器组ID。
  scaling_configuration.instance_config.tenancy
    string    在专属主机上创建弹性云服务器。
  scaling_configuration.instance_config.dedicated_host_id
    string    专属主机的ID。
  scaling_configuration.instance_config.market_type
    string    云服务器的计费模式，可以选择竞价计费或按需计费。
  scaling_configuration.instance_config.multi_flavor_priority_policy
    string    使用伸缩配置创建云主机的时候，多规格使用的优先级策略。
    
    PICK_FIRST（默认）：选择优先，虚拟机扩容时规格的选择按照flavorRef列表的顺序进行优先级排序。
    COST_FIRST：成本优化，虚拟机扩容时规格的选择按照价格最优原则进行优先级排序。
  scaling_configuration.instance_config.cpu_options.hw_cpu_threads
    integer    是否关闭实例超线程，1是关闭，2是开启
  scaling_configuration.instance_config.tags.[N].key
    string    资源标签键。最大长度36个unicode字符。key不能为空。（搜索时不对此参数做校验）。最多为10个，不能为空或者空字符串。且不能重复。
  scaling_configuration.instance_config.tags.[N].value
    string    资源标签值列表，每个值最大长度43个unicode字符，每个key下最多为10个，同一个key中values不能重复。
    
    “*”为系统保留字符，如果value是以“*”开头表示按照“*”后面的值全模糊匹配。不能只传入“*”。
    如果values为空列表但不可缺省，则表示any_value（查询任意value）。value之间为或的关系。
  scaling_configuration.instance_config.tag_transmission_policy
    string    标签传递策略，OVERRIDE表示扩容时使用伸缩配置标签，SUPPRESS表示扩容时使用伸缩组标签，默认SUPPRESS
  scaling_configuration.create_time
    string    创建伸缩配置的时间，遵循UTC时间。
  scaling_configuration.scaling_group_id
    string    绑定该伸缩配置的伸缩组ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "scaling_configurations": {
    "create_time": "2018-07-23T01:04:07Z",
    "instance_config": {
      "adminPass": "***",
      "disk": [
        {
          "disk_type": "SYS",
          "size": 40,
          "volume_type": "SATA"
        }
      ],
      "flavorRef": "s2.medium.2",
      "imageRef": "4ffe0dc8-ac16-4d3a-a1e9-5640e4930cea",
      "key_fingerprint": "SHA256:eX6af8hJmcx0FPZu36+E7w8snfp1JwyLb7Qc7qADeIs",
      "key_name": "KeyPair-4671-test",
      "metadata": {},
      "multi_flavor_priority_policy": "PICK_FIRST",
      "security_groups": [
        {
          "id": "c7033a8e-77bd-41db-a6f4-5788c0bb7fa9"
        }
      ]
    },
    "scaling_configuration_id": "6afe46f9-7d3d-4046-8748-3b2a1085ad86",
    "scaling_configuration_name": "config-name-1",
    "scaling_group_id": "4201a1cd-461c-447e-aa7a-a85aeabea5a3",
    "tenant": "ce061903a53545dcaddb300093b477d2"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
