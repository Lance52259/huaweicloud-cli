# ListShares

获取文件系统列表

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sfs-turbo/shares/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    设置返回的文件系统个数的最大值，不填默认为1000个
  --offset
    optional    integer    query    设置返回的文件系统的偏移量。
```

## 请求示例

```bash
hcloud SFSTurbo ListShares --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  shares.[N].action_progress.CREATING
    string    创建文件系统的进度。
  shares.[N].version
    string    SFS Turbo文件系统的版本号。
  shares.[N].avail_capacity
    string    SFS Turbo文件系统剩余容量，单位GB。
  shares.[N].availability_zone
    string    SFS Turbo文件系统所在可用区编码。
  shares.[N].az_name
    string    SFS Turbo文件系统所在可用区名称。
  shares.[N].created_at
    string    创建时间。UTC时间，例如：2018-11-19T04:02:03
  shares.[N].crypt_key_id
    string    用户指定的加密密钥ID，非加密盘时不返回。
  shares.[N].expand_type
    string    如果是增强版文件系统，该字段返回bandwidth；如果是20MB/s/TiB、40MB/s/TiB、125MB/s/TiB、250MB/s/TiB、500MB/s/TiB、1000MB/s/TiB，该字段返回hpc；否则不返回。
  shares.[N].export_location
    string    SFS Turbo文件系统的挂载端点。例如"192.168.0.90:/"。如果文件系统正在创建，该字段不返回。
  shares.[N].id
    string    SFS Turbo的文件系统ID。
  shares.[N].name
    string    创建时指定的SFS Turbo文件系统名称。
  shares.[N].pay_model
    string    SFS Turbo文件系统的计费模式。'0'代表按需付费，'1'代表包周期计费。如果文件系统正在创建，该字段不返回。
  shares.[N].region
    string    SFS Turbo文件系统所在区域。
  shares.[N].security_group_id
    string    用户指定的安全组ID。
  shares.[N].share_proto
    string    SFS Turbo文件系统的协议类型，当前为NFS或 CIFS。
  shares.[N].share_type
    string    SFS Turbo文件系统性能类型，包括“STANDARD”标准型和“PERFORMANCE”性能型。
  shares.[N].size
    string    SFS Turbo文件系统总容量，单位GB。
  shares.[N].status
    string    SFS Turbo文件系统的状态。'100'表示创建中，'200'表示可用，'303'表示创建失败，'800'表示实例被冻结。
  shares.[N].sub_status
    string    SFS Turbo文件系统的子状态。当用户未对文件系统有修改类操作时，该字段不返回。
    '121'表示扩容中；'132'表示修改安全组中；'137'表示添加VPC中；'138'表示删除VPC中；'150'表示配置联动后端中；'151'表示删除联动后端配置中。
    '221'表示扩容成功；'232'表示修改安全组成功；'237'表示添加VPC成功；'238'表示删除VPC成功；'250'表示配置联动后端成功；'251'表示删除联动后端配置成功。
    '321'表示扩容失败；'332'表示修改安全组失败；'337'表示添加VPC失败；'338'表示删除VPC失败；'350'表示配置联动后端失败；'351'表示删除联动后端配置失败。
  shares.[N].subnet_id
    string    用户指定的子网的网络ID。
  shares.[N].vpc_id
    string    用户指定的VPC ID。
  shares.[N].enterprise_project_id
    string    SFS Turbo文件系统绑定的企业项目ID。
  shares.[N].tags.[N].key
    string    标签的键。
    
    最大长度128个字符。 
    
    key不能为空，不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。只能包含大写字母、小写字母、数字，特殊字符"-"和"_"。
  shares.[N].tags.[N].value
    string    标签的值。
    
    每个值最大长度255个字符，可以为空字符串。
    
    不能包含非打印字符ASCII(0-31)，“=”,“*”,“<”,“>”,“\”,“,”,“|”,“/”。只能包含大写字母、小写字母、数字，特殊字符"-"和"_"。
  shares.[N].optional_endpoint
    string    可选的挂载IP地址。上一代文件系统规格类型不返回该字段。
  shares.[N].hpc_bw
    string    文件系统的带宽规格。
    - "20M"表示20MB/s/TiB
    - "40M"表示40MB/s/TiB
    - "125M"表示125MB/s/TiB
    - "250M"表示250MB/s/TiB
    - "500M"表示500MB/s/TiB 
    - "1000M"表示1000MB/s/TiB 
    - "2G"、"4G"、"8G"、"16G"、"24G"、"32G"或"48G"表示HPC缓存型的带宽规格。
  shares.[N].instanceId
    string    文件系统规格的节点id，为预留字段，不具备实际含义。
  shares.[N].instanceType
    string    文件系统规格的节点类型，为预留字段，不具备实际含义。
  shares.[N].statusDetail
    string    文件系统的请求ID，为预留字段，不具备实际含义。
  shares.[N].features.backup.is_support
    boolean    文件系统是否支持该特性
  shares.[N].features.backup.message
    string    文件系统是否支持该特性的详细信息
  shares.[N].features.backup.msg_code
    string    文件系统是否支持该特性的详细信息
  count
    integer    SFS Turbo文件系统的数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "shares": [
    {
      "action_progress": {
        "CREATING": "string"
      },
      "avail_capacity": "string",
      "availability_zone": "string",
      "az_name": "string",
      "created_at": "string",
      "crypt_key_id": "string",
      "enterprise_project_id": "string",
      "expand_type": "string",
      "export_location": "string",
      "features": {
        "backup": {
          "is_support": true,
          "message": "string",
          "msg_code": "string"
        }
      },
      "hpc_bw": "string",
      "id": "string",
      "instanceId": "string",
      "instanceType": "string",
      "name": "string",
      "optional_endpoint": "string",
      "pay_model": "0",
      "region": "string",
      "security_group_id": "string",
      "share_proto": "string",
      "share_type": "string",
      "size": "string",
      "status": "string",
      "statusDetail": "string",
      "sub_status": "string",
      "subnet_id": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "version": "string",
      "vpc_id": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
