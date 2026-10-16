# ShowShare

查询SFS Turbo文件系统详细信息。

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
```

## 请求示例

```bash
hcloud SFSTurbo ShowShare --cli-profile=profileName --project_id=value --share_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  action_progress.CREATING
    string    创建文件系统的进度。
  version
    string    SFS Turbo文件系统的版本号。
  avail_capacity
    string    SFS Turbo文件系统剩余容量，单位GB。
  availability_zone
    string    SFS Turbo文件系统所在可用区编码。
  az_name
    string    SFS Turbo文件系统所在可用区名称。
  created_at
    string    创建时间。UTC时间，例如：2018-11-19T04:02:03
  crypt_key_id
    string    用户指定的加密密钥ID，非加密盘时不返回。
  expand_type
    string    如果是增强版文件系统，该字段返回bandwidth；如果是20MB/s/TiB、40MB/s/TiB、125MB/s/TiB、250MB/s/TiB、500MB/s/TiB、1000MB/s/TiB，该字段返回hpc；否则不返回。
  export_location
    string    SFS Turbo文件系统的挂载端点。例如"192.168.0.90:/"。如果文件系统正在创建，该字段不返回。
  id
    string    SFS Turbo的文件系统ID。
  name
    string    创建时指定的SFS Turbo文件系统名称。
  pay_model
    string    SFS Turbo文件系统的计费模式。'0'代表按需付费，'1'代表包周期计费。如果文件系统正在创建，该字段不返回。
  region
    string    SFS Turbo文件系统所在区域。
  security_group_id
    string    用户指定的安全组ID。
  share_proto
    string    SFS Turbo文件系统的协议类型，当前为NFS或 CIFS。
  share_type
    string    SFS Turbo文件系统性能类型，包括“STANDARD”标准型和“PERFORMANCE”性能型。
  size
    string    SFS Turbo文件系统总容量，单位GB。
  status
    string    SFS Turbo文件系统的状态。'100'表示创建中，'200'表示可用，'303'表示创建失败，'800'表示实例被冻结。
  sub_status
    string    SFS Turbo文件系统的子状态。当用户未对文件系统有修改类操作时，该字段不返回。
    '121'表示扩容中；'132'表示修改安全组中；'137'表示添加VPC中；'138'表示删除VPC中；'150'表示配置联动后端中；'151'表示删除联动后端配置中。
    '221'表示扩容成功；'232'表示修改安全组成功；'237'表示添加VPC成功；'238'表示删除VPC成功；'250'表示配置联动后端成功；'251'表示删除联动后端配置成功。
    '321'表示扩容失败；'332'表示修改安全组失败；'337'表示添加VPC失败；'338'表示删除VPC失败；'350'表示配置联动后端失败；'351'表示删除联动后端配置失败。
  subnet_id
    string    用户指定的子网的网络ID。
  vpc_id
    string    用户指定的VPC ID。
  enterprise_project_id
    string    SFS Turbo文件系统绑定的企业项目ID。
  tags.[N].key
    string    标签的键。
    
    最大长度128个字符。 
    
    key不能为空，不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。只能包含大写字母、小写字母、数字，特殊字符"-"和"_"。
  tags.[N].value
    string    标签的值。
    
    每个值最大长度255个字符，可以为空字符串。
    
    不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。只能包含大写字母、小写字母、数字，特殊字符"-"和"_"。
  optional_endpoint
    string    可选的挂载IP地址。上一代文件系统规格类型不返回该字段。
  hpc_bw
    string    文件系统的带宽规格。
    - "20M"表示20MB/s/TiB
    - "40M"表示40MB/s/TiB
    - "125M"表示125MB/s/TiB
    - "250M"表示250MB/s/TiB
    - "500M"表示500MB/s/TiB 
    - "1000M"表示1000MB/s/TiB 
    - "2G"、"4G"、"8G"、"16G"、"24G"、"32G"或"48G"表示HPC缓存型的带宽规格。
  instanceId
    string    文件系统规格的节点id，为预留字段，不具备实际含义。
  instanceType
    string    文件系统规格的节点类型，为预留字段，不具备实际含义。
  statusDetail
    string    文件系统的请求ID，为预留字段，不具备实际含义。
  features.backup.is_support
    boolean    文件系统是否支持该特性
  features.backup.message
    string    文件系统是否支持该特性的详细信息
  features.backup.msg_code
    string    文件系统是否支持该特性的详细信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action_progress": {},
  "avail_capacity": "600.00",
  "availability_zone": "example",
  "az_name": "example",
  "created_at": "2018-11-19T04:02:03",
  "export_location": "192.168.xx.xx:/",
  "id": "8fba8253-c914-439d-ae8b-d5c89d0bf5e8",
  "name": "sfs-turbo-8468",
  "pay_model": "0",
  "region": "example",
  "security_group_id": "50586458-aec9-442c-bb13-e08ddc6f1b7a",
  "share_proto": "NFS",
  "share_type": "STANDARD",
  "size": "600.00",
  "status": "200",
  "sub_status": "221",
  "subnet_id": "86fc01ea-8ec8-409d-ba7a-e0ea16d4fd97",
  "version": "1.0.0",
  "vpc_id": "b24e39e1-bc0c-475b-ae0c-aef9cf240af3"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
