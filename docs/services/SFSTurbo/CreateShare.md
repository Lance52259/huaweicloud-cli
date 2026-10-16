# CreateShare

创建文件系统。

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sfs-turbo/shares`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share.availability_zone
    required    string    body    文件系统所在可用区(az)的编码
  --share.name
    required    string    body    SFS Turbo文件系统的名称。长度为4~64位，必须以字母开头，可以包含字母、数字、中划线、下划线，不能包含其他的特殊字符，不区分大小写。
  --share.security_group_id
    required    string    body    用户在某一区域下的安全组ID。
  --share.share_proto
    required    string    body    - NFS（Network File System），即网络文件系统。一种使用于分散式文件系统的协议，通过网络让不同的机器、不同的操作系统能够彼此分享数据。Linux系统建议使用NFS协议类型的文件系统。
    - CIFS（Common Internet File System），通用Internet文件系统，是一种网络文件系统访问协议。CIFS协议是SMB协议的方言（定义特定版本的协议的消息数据包集称为方言），CIFS协议也是公共的或开放的SMB协议版本，它使程序可以访问远程Internet计算机上的文件并要求此计算机提供服务。通过CIFS协议，可实现Windows系统主机之间的网络文件共享。CIFS类型的文件系统不支持使用Linux操作系统的云服务器进行挂载。Windows系统建议使用CIFS协议类型的文件系统。
  --share.share_type
    required    string    body    文件系统类型，有效值为STANDARD或者PERFORMANCE。当文件系统正在创建时，该字段不返回。
    
    - SFS Turbo上一代文件系统规格类型：标准型和标准型增强版填写STANDARD，性能型和性能型增强版填写PERFORMANCE。
    
    - 20MB/s/TiB、40MB/s/TiB、125MB/s/TiB、250MB/s/TiB、500MB/s/TiB、1000MB/TiB：不校验该字段，填写STANDARD或者PERFORMANCE。
    
    - HPC缓存型：不校验该字段，填写STANDARD或者PERFORMANCE。
  --share.size
    required    integer    body    - SFS Turbo上一代文件系统规格类型-文件系统容量：取值范围为500~32768，单位为GiB。
    
    - SFS Turbo上一代文件系统规格类型-增强版文件系统：在“metadata”字段中设置了expand_type="bandwidth"，则容量范围为10240~327680，单位为GiB。
    
    - 20MB/s/TiB：在“metadata”字段中设置了expand_type="hpc"、hpc_bw="20M"，则容量范围为3686~1048576，单位为GiB。容量必须为1.2TiB的倍数，换算为GiB后需要向下取整。如3.6TiB->3686GiB, 4.8TiB->4915GiB，8.4TiB->8601GiB。
    
    - 40MB/s/TiB：在“metadata”字段中设置了expand_type="hpc"、hpc_bw="40M"，则容量范围为1228~1048576，单位为GiB。容量必须为1.2TiB的倍数，换算为GiB后需要向下取整。如3.6TiB->3686GiB, 4.8TiB->4915GiB，8.4TiB->8601GiB。
    
    - 125MB/s/TiB：在“metadata”字段中设置了expand_type="hpc"、hpc_bw="125M"，则容量范围为1228~1048576，单位为GiB。容量必须为1.2TiB的倍数，换算为GiB后需要向下取整。如3.6TiB->3686GiB, 4.8TiB->4915GiB，8.4TiB->8601GiB。
    
    - 250MB/s/TiB：在“metadata”字段中设置了expand_type="hpc"、hpc_bw="250M"，则容量范围为1228~1048576，单位为GiB。容量必须为1.2TiB的倍数，换算为GiB后需要向下取整。如3.6TiB->3686GiB, 4.8TiB->4915GiB，8.4TiB->8601GiB。
    
    - 500MB/s/TiB：在“metadata”字段中设置了expand_type="hpc"、hpc_bw="500M"，则容量范围为1228~1048576，单位为GiB。容量必须为1.2TiB的倍数，换算为GiB后需要向下取整。如3.6TiB->3686GiB, 4.8TiB->4915GiB，8.4TiB->8601GiB。
    
    - 1000MB/s/TiB：在“metadata”字段中设置了expand_type="hpc"、hpc_bw="1000M"，则容量范围为1228~1048576，单位为GiB。容量必须为1.2TiB的倍数，换算为GiB后需要向下取整。如3.6TiB->3686GiB, 4.8TiB->4915GiB，8.4TiB->8601GiB。
    
    - HPC缓存型文件系统：在“metadata”字段中设置了expand_type="hpc_cache"，则容量范围为4096~1048576，单位为GiB。不同带宽，起步容量不一样，步长均为1TiB。如2GB/s带宽，起步容量为4TiB，即4096GiB；4GB/s带宽，起步容量为8TiB，即8192GiB；8GB/s带宽，起步容量为16TiB，即16384GiB。
  --share.subnet_id
    required    string    body    用户在VPC下面的子网的网络ID。
  --share.vpc_id
    required    string    body    用户在某一区域下的VPC ID。
  --bss_param.is_auto_pay
    optional    integer    body    是否生成订单后自动扣款。0表示不自动续费，1表示自动续费。
  --bss_param.is_auto_renew
    optional    integer    body    是否自动续费。0表示不自动续费，1表示自动续费。
  --bss_param.period_num
    optional    integer    body    包周期订购的周期数
  --bss_param.period_type
    optional    integer    body    包周期的类型，可选包年或包月，2 表示包月，3 表示包年
  --share.backup_id
    optional    string    body    备份ID，从备份创建文件系统时为必选。
  --share.description
    optional    string    body    文件系统描述信息，长度为0~255。当前不支持。
  --share.enterprise_project_id
    optional    string    body    创建文件系统时，给文件系统绑定的企业项目ID。
  --share.metadata.auto_create_security_group_rules
    optional    string    body    是否自动创建安全组规则。"true"表示自动创建安全组规则，"false"表示不自动创建安全组规则。默认值是"true"。
  --share.metadata.crypt_key_id
    optional    string    body    要创加密文件系统，该字段传KMS服务专业版密钥的ID。
  --share.metadata.dedicated_flavor
    optional    string    body    创专属文件系统，要创建的虚拟机的规格。
  --share.metadata.dedicated_storage_id
    optional    string    body    创专属文件系统，要指定一个专属分布式存储的ID。
  --share.metadata.expand_type
    optional    string    body    扩展类型；当文件系统正在创建时，该字段不返回。
    
    - 创建增强型、20MB/s/TiB、40MB/s/TiB、125MB/s/TiB、250MB/s/TiB、500MB/s/TiB、1000MB/s/TiB、HPC缓存型文件系统时，该参数必填。
    
    - 创建增强型的文件系统，包括标准型-增强版和性能型-增强版，需要填写"bandwidth"。
    
    - 创建20MB/s/TiB、40MB/s/TiB、125MB/s/TiB、250MB/s/TiB、500MB/s/TiB、1000MB/s/TiB文件系统，需要填写"hpc"。
    
    - 创建HPC缓存型，需要填写"hpc_cache"。
  --share.metadata.hpc_bw
    optional    string    body    文件系统的带宽规格。
    
    创建20MB/s/TiB、40MB/s/TiB、125MB/s/TiB、250MB/s/TiB、500MB/s/TiB、1000MB/s/TiB、HPC缓存型文件系统时，该参数必填。
    
    20MB/s/TiB，填写"20M"。 40MB/s/TiB，填写"40M"。 125MB/s/TiB，填写"125M"。 250MB/s/TiB，填写"250M"。 500MB/s/TiB，填写"500M"。 1000MB/s/TiB，填写"1000M"。 HPC缓存型，填写"2G"、"4G"、"8G"、"16G"、"24G"、"32G"或"48G"。
  --share.metadata.vault_id
    optional    string    body    存储库ID。
  --share.tags.[N].key
    optional    string    body    标签的键。
    
    最大长度128个字符。 
    
    key不能为空，不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。只能包含大写字母、小写字母、数字，特殊字符"-"和"_"。
  --share.tags.[N].value
    optional    string    body    标签的值。
    
    每个值最大长度255个字符，可以为空字符串。
    
    不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。只能包含大写字母、小写字母、数字，特殊字符"-"和"_"。
```

## 请求示例

1. 执行 `hcloud SFSTurbo CreateShare --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SFSTurbo CreateShare --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bss_param": {
      "is_auto_pay": 1,
      "is_auto_renew": 1,
      "period_num": 1,
      "period_type": 1
    },
    "share": {
      "availability_zone": "value",
      "backup_id": "value",
      "description": "value",
      "enterprise_project_id": "value",
      "metadata": {
        "auto_create_security_group_rules": "value",
        "crypt_key_id": "value",
        "dedicated_flavor": "value",
        "dedicated_storage_id": "value",
        "expand_type": "value",
        "hpc_bw": "value",
        "vault_id": "value"
      },
      "name": "value",
      "security_group_id": "value",
      "share_proto": "value",
      "share_type": "value",
      "size": 1,
      "subnet_id": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "vpc_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud SFSTurbo CreateShare --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    创建的SFS Turbo文件系统ID。
  name
    string    创建的SFS Turbo文件系统名称。
  status
    string    SFS Turbo文件系统的状态
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "id": "708c017c-54b5-429a-a098-7692e23fa518",
  "name": "sfs-turbo-test",
  "status": "100"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
