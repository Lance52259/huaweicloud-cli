# ListTemplates

查询弹性云服务器模板列表，迁移时选择“新建服务器”时可使用该模板创建弹性云服务器。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`GET /v3/vm/templates`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --availability_zone
    optional    string    query    可用区
  --id
    optional    string    query    模板id
  --limit
    optional    integer    query    分页大小，不传值默认为50
  --name
    optional    string    query    模板名称
  --offset
    optional    integer    query    偏移量，不传值默认为0
  --region
    optional    string    query    Region ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SMS ListTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS ListTemplates --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "availability_zone": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "region": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMS ListTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    模板个数
  templates.[N].id
    string    模板ID
  templates.[N].name
    string    模板名称
  templates.[N].is_template
    string    是否是通用模板，如果模板关联一个任务，则不算通用模板
  templates.[N].region
    string    Region信息
  templates.[N].projectid
    string    项目ID
  templates.[N].target_server_name
    string    目标端服务器名称
  templates.[N].availability_zone
    string    可用区
  templates.[N].volumetype
    string    数据盘磁盘类型
    SAS:串行连接SCSI
    SSD:固态硬盘
    SATA:串口硬盘
  templates.[N].flavor
    string    虚拟机规格
  templates.[N].vpc.id
    string    虚拟私有云ID，如果是自动创建，填“autoCreate”
  templates.[N].vpc.name
    string    虚拟私有云名称
  templates.[N].vpc.cidr
    string    VPC的网段，默认192.168.0.0/16
  templates.[N].nics.[N].id
    string    子网ID，如果是自动创建，使用"autoCreate"
  templates.[N].nics.[N].name
    string    子网名称
  templates.[N].nics.[N].cidr
    string    子网网关/掩码
  templates.[N].nics.[N].ip
    string    虚拟机IP地址，如果没有这个字段，自动分配IP
  templates.[N].security_groups.[N].id
    string    安全组ID
  templates.[N].security_groups.[N].name
    string    安全组名称
  templates.[N].publicip.type
    string    弹性公网IP类型，默认为5_bgp。
    详细类型请参考EIP服务API文档中“查询弹性公网IP详情”部分，查看响应参数的中type字段描述
  templates.[N].publicip.bandwidth_size
    integer    带宽大小，单位：Mbit/s。
    调整带宽时的最小单位会根据带宽范围不同存在差异。
    小于等于300Mbit/s，默认最小单位为1Mbit/s。300Mbit/s~1000Mbit/s，默认最小单位为50Mbit/s。大于1000Mbit/s：默认最小单位为500Mbit/s。
  templates.[N].publicip.bandwidth_share_type
    string    带宽共享类型（长文本信息，非枚举数据，来源于EIP服务）
    详细类型请参考EIP服务API文档中“查询弹性公网IP详情”部分，查看响应参数的中bandwidth_share_type字段描述
  templates.[N].disk.[N].id
    integer    磁盘ID
  templates.[N].disk.[N].index
    integer    磁盘序号，从0开始
  templates.[N].disk.[N].name
    string    磁盘名称
  templates.[N].disk.[N].disktype
    string    磁盘类型，同volumetype字段（非枚举数据，来源于EVS服务）
    详细类型请参考EIP服务API文档中“查询单个云硬盘详情”部分，查看响应参数的中volume_type字段描述
  templates.[N].disk.[N].size
    integer    磁盘大小，单位：GB
  templates.[N].disk.[N].device_use
    string    磁盘使用
  templates.[N].data_volume_type
    string    数据盘磁盘类型
    SAS:串行连接SCSI
    SSD:固态硬盘
    SATA:串口硬盘
  templates.[N].target_password
    string    目的端密码
  templates.[N].image_id
    string    用户选择镜像版本Id值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 9,
  "templates": [
    {
      "availability_zone": "availability_zone",
      "flavor": "s2.large.2",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "image_id": "",
      "name": "test",
      "nics": [
        {
          "cidr": "192.168.1.0/24",
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "ip": "",
          "name": "subnet-dfdb(192.168.1.0/24)"
        }
      ],
      "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
      "region": "region",
      "security_groups": [
        {
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "name": "default(Inbound:tcp/8900,8899,3389,22; Outbound:--)"
        }
      ],
      "volumetype": "SATA",
      "vpc": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "name": "vpc-dfdb"
      }
    },
    {
      "availability_zone": "availability_zone",
      "flavor": "s6.large.2",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "image_id": "",
      "name": "test1",
      "nics": [
        {
          "cidr": "192.168.1.0/24",
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "ip": "",
          "name": "subnet-13d6(192.168.1.0/24)"
        }
      ],
      "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
      "region": "region",
      "security_groups": [
        {
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "name": "sms-1568190885(Inbound:tcp/8900,8899,3389; Outbound:--)"
        }
      ],
      "volumetype": "SATA",
      "vpc": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "name": "vpc-13d6"
      }
    },
    {
      "availability_zone": "availability_zone",
      "flavor": "s2.large.2",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "image_id": "",
      "name": "test2",
      "nics": [
        {
          "cidr": "192.168.0.0/24",
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "ip": "",
          "name": "subnet-testcloud(192.168.0.0/24)"
        }
      ],
      "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
      "region": "region",
      "security_groups": [],
      "volumetype": "SATA",
      "vpc": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "name": "vpc-testcloud(192.168.0.0/16)"
      }
    },
    {
      "availability_zone": "availability_zone",
      "flavor": "s2.large.2",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "image_id": "",
      "name": "fdff",
      "nics": [
        {
          "cidr": "192.168.5.0/24",
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "ip": "",
          "name": "subnet-cf42(192.168.5.0/24)"
        }
      ],
      "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
      "region": "region",
      "security_groups": [
        {
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "name": "sg-smt-test(Inbound:tcp/3389,8899,22,8900; Outbound:--)"
        }
      ],
      "volumetype": "SATA",
      "vpc": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "name": "vpc-migration(192.168.0.0/16)"
      }
    },
    {
      "availability_zone": "availability_zone",
      "flavor": "s2.medium.2",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "image_id": "",
      "name": "test3",
      "nics": [],
      "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
      "region": "region",
      "security_groups": [],
      "volumetype": "SATA",
      "vpc": {}
    },
    {
      "availability_zone": "availability_zone",
      "flavor": "s2.small.1",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "image_id": "",
      "name": "test_linux_childproj",
      "nics": [
        {
          "cidr": "192.168.0.0/16",
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "ip": "",
          "name": "sms-1567992646(192.168.0.0/16)"
        }
      ],
      "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
      "region": "region",
      "security_groups": [
        {
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "name": "sg-7e50(Inbound:tcp/8900,8899,3389,22; Outbound:--)"
        }
      ],
      "volumetype": "SATA",
      "vpc": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "name": "sms-1567992634(192.168.0.0/16)"
      }
    },
    {
      "availability_zone": "availability_zone",
      "flavor": "s2.large.2",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "image_id": "",
      "name": "12212",
      "nics": [
        {
          "cidr": "192.168.1.0/24",
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "ip": "",
          "name": "subnet-migration(192.168.1.0/24)"
        }
      ],
      "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
      "region": "region",
      "security_groups": [
        {
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "name": "SMT-Windows(Inbound:tcp/8443,8899,8900,22,3389;icmp; Outbound:--)"
        }
      ],
      "volumetype": "SATA",
      "vpc": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "name": "vpc-migration(192.168.0.0/16)"
      }
    },
    {
      "availability_zone": "availability_zone",
      "flavor": "s2.medium.2",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "image_id": "",
      "name": "test4",
      "nics": [],
      "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
      "region": "region",
      "security_groups": [],
      "volumetype": "SATA",
      "vpc": {}
    },
    {
      "availability_zone": "availability_zone",
      "flavor": "s2.large.2",
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "image_id": "",
      "name": "dddd",
      "nics": [
        {
          "cidr": "192.168.0.0/16",
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
          "ip": "",
          "name": "sms-1566979244(192.168.0.0/16)"
        }
      ],
      "projectid": "xxxxxxxxxxxxxxxxxxxxxxxx00000001",
      "region": "region",
      "security_groups": [],
      "volumetype": "SATA",
      "vpc": {
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
        "name": "sms-1566979232(192.168.0.0/16)"
      }
    }
  ]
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
