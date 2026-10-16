# ShowTemplate

查询指定ID的弹性云服务器模板信息。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`GET /v3/vm/templates/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    需要查询的模板信息的ID
```

## 请求示例

```bash
hcloud SMS ShowTemplate --cli-profile=profileName --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  template.id
    string    模板ID
  template.name
    string    模板名称
  template.is_template
    string    是否是通用模板，如果模板关联一个任务，则不算通用模板
  template.region
    string    Region信息
  template.projectid
    string    项目ID
  template.target_server_name
    string    目标端服务器名称
  template.availability_zone
    string    可用区
  template.volumetype
    string    数据盘磁盘类型
    SAS:串行连接SCSI
    SSD:固态硬盘
    SATA:串口硬盘
  template.flavor
    string    虚拟机规格
  template.vpc.id
    string    虚拟私有云ID，如果是自动创建，填“autoCreate”
  template.vpc.name
    string    虚拟私有云名称
  template.vpc.cidr
    string    VPC的网段，默认192.168.0.0/16
  template.nics.[N].id
    string    子网ID，如果是自动创建，使用"autoCreate"
  template.nics.[N].name
    string    子网名称
  template.nics.[N].cidr
    string    子网网关/掩码
  template.nics.[N].ip
    string    虚拟机IP地址，如果没有这个字段，自动分配IP
  template.security_groups.[N].id
    string    安全组ID
  template.security_groups.[N].name
    string    安全组名称
  template.publicip.type
    string    弹性公网IP类型，默认为5_bgp。
    详细类型请参考EIP服务API文档中“查询弹性公网IP详情”部分，查看响应参数的中type字段描述
  template.publicip.bandwidth_size
    integer    带宽大小，单位：Mbit/s。
    调整带宽时的最小单位会根据带宽范围不同存在差异。
    小于等于300Mbit/s，默认最小单位为1Mbit/s。300Mbit/s~1000Mbit/s，默认最小单位为50Mbit/s。大于1000Mbit/s：默认最小单位为500Mbit/s。
  template.publicip.bandwidth_share_type
    string    带宽共享类型（长文本信息，非枚举数据，来源于EIP服务）
    详细类型请参考EIP服务API文档中“查询弹性公网IP详情”部分，查看响应参数的中bandwidth_share_type字段描述
  template.disk.[N].id
    integer    磁盘ID
  template.disk.[N].index
    integer    磁盘序号，从0开始
  template.disk.[N].name
    string    磁盘名称
  template.disk.[N].disktype
    string    磁盘类型，同volumetype字段（非枚举数据，来源于EVS服务）
    详细类型请参考EIP服务API文档中“查询单个云硬盘详情”部分，查看响应参数的中volume_type字段描述
  template.disk.[N].size
    integer    磁盘大小，单位：GB
  template.disk.[N].device_use
    string    磁盘使用
  template.data_volume_type
    string    数据盘磁盘类型
    SAS:串行连接SCSI
    SSD:固态硬盘
    SATA:串口硬盘
  template.target_password
    string    目的端密码
  template.image_id
    string    用户选择镜像版本Id值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "template": {
    "availability_zone": "availability_zone",
    "disk": [
      {
        "disktype": "",
        "index": 0,
        "name": "system",
        "size": 40
      }
    ],
    "flavor": "s2.large.2",
    "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
    "image_id": "",
    "name": "test1025",
    "nics": [
      {
        "cidr": "192.168.0.0/24",
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "ip": "",
        "name": "subnet-testcloud(192.168.0.0/24)"
      }
    ],
    "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
    "publicip": {
      "bandwidth_share_type": "PER",
      "bandwidth_size": 5,
      "type": "5_bgp"
    },
    "region": "region",
    "security_groups": [],
    "target_server_name": "",
    "volumetype": "",
    "vpc": {
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "name": "vpc-testcloud(192.168.0.0/16)"
    }
  }
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
