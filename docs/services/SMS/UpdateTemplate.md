# UpdateTemplate

修改源端模板信息。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`PUT /v3/vm/templates/{{id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --id
    required    string    path    需要修改信息的模板的ID
  --template.availability_zone
    optional    string    body    可用区
  --template.data_volume_type
    optional    string    body    数据盘磁盘类型
    （非枚举数据，来源于EVS服务）
    常见类型如：SAS:串行连接SCSI，SSD:固态硬盘，SATA:串口硬盘等。
    详细类型请参考EIP服务API文档中“查询单个云硬盘详情”部分，查看响应参数的中volume_type字段描述
  --template.disk.[N].device_use
    optional    string    body    磁盘使用
  --template.disk.[N].disktype
    optional    string    body    磁盘类型，同volumetype字段（非枚举数据，来源于EVS服务）
    详细类型请参考EIP服务API文档中“查询单个云硬盘详情”部分，查看响应参数的中volume_type字段描述
  --template.disk.[N].id
    optional    integer    body    磁盘ID
  --template.disk.[N].index
    optional    integer    body    磁盘序号，从0开始
  --template.disk.[N].name
    optional    string    body    磁盘名称
  --template.disk.[N].size
    optional    integer    body    磁盘大小，单位：GB
  --template.flavor
    optional    string    body    虚拟机规格
  --template.image_id
    optional    string    body    新建目的虚拟机用户选择的镜像版本Id值
  --template.is_template
    optional    boolean    body    是否是通用模板，如果模板关联一个任务，则不算通用模板
  --template.name
    optional    string    body    模板名称
    仅由中文字符、下划线、短横线、数字、英文大小写字母组成
  --template.nics.[N].cidr
    optional    string    body    子网网关/掩码
  --template.nics.[N].id
    optional    string    body    子网ID，如果是自动创建，使用"autoCreate"
  --template.nics.[N].ip
    optional    string    body    虚拟机IP地址，如果没有这个字段，自动分配IP
  --template.nics.[N].name
    optional    string    body    子网名称
  --template.projectid
    optional    string    body    项目ID
  --template.publicip.bandwidth_share_type
    optional    string    body    带宽共享类型（长文本信息，非枚举数据，来源于EIP服务）
    详细类型请参考EIP服务API文档中“查询弹性公网IP详情”部分，查看响应参数的中bandwidth_share_type字段描述
  --template.publicip.bandwidth_size
    optional    integer    body    带宽大小，单位：Mbit/s。
    调整带宽时的最小单位会根据带宽范围不同存在差异。
    小于等于300Mbit/s，默认最小单位为1Mbit/s。300Mbit/s~1000Mbit/s，默认最小单位为50Mbit/s。大于1000Mbit/s：默认最小单位为500Mbit/s。
  --template.publicip.type
    optional    string    body    弹性公网IP类型，默认为5_bgp。
    详细类型请参考EIP服务API文档中“查询弹性公网IP详情”部分，查看响应参数的中type字段描述
  --template.region
    optional    string    body    Region信息
  --template.security_groups.[N].id
    optional    string    body    安全组ID
  --template.security_groups.[N].name
    optional    string    body    安全组名称
  --template.target_password
    optional    string    body    目的端密码
  --template.target_server_name
    optional    string    body    目标端服务器名称
  --template.volumetype
    optional    string    body    磁盘类型
    （非枚举数据，来源于EVS服务）
    常见类型如：SAS:串行连接SCSI，SSD:固态硬盘，SATA:串口硬盘等。
    详细类型请参考EIP服务API文档中“查询单个云硬盘详情”部分，查看响应参数的中volume_type字段描述
  --template.vpc.cidr
    optional    string    body    VPC的网段，默认192.168.0.0/16
  --template.vpc.id
    optional    string    body    虚拟私有云ID，如果是自动创建，填“autoCreate”
  --template.vpc.name
    optional    string    body    虚拟私有云名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SMS UpdateTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS UpdateTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "template": {
      "availability_zone": "string",
      "data_volume_type": "string",
      "disk": [
        {
          "device_use": "string",
          "disktype": "string",
          "id": 0,
          "index": 0,
          "name": "string",
          "size": 0
        }
      ],
      "flavor": "string",
      "image_id": "string",
      "is_template": true,
      "name": "string",
      "nics": [
        {
          "cidr": "string",
          "id": "string",
          "ip": "string",
          "name": "string"
        }
      ],
      "projectid": "string",
      "publicip": {
        "bandwidth_share_type": "string",
        "bandwidth_size": 0,
        "type": "string"
      },
      "region": "string",
      "security_groups": [
        {
          "id": "string",
          "name": "string"
        }
      ],
      "target_password": "string",
      "target_server_name": "string",
      "volumetype": "string",
      "vpc": {
        "cidr": "string",
        "id": "string",
        "name": "string"
      }
    }
  },
  "path": {
    "id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMS UpdateTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    修改模板信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{}"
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
