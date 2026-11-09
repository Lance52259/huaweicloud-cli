# CreateClusterV2

该接口用于创建集群。
集群必须要运行在VPC之内，创建集群前，您需要先创建VPC，并获取VPC和子网的id。
该接口为异步接口，创建集群需要10～15分钟。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/clusters`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster.availability_zones.[N]
    optional    array<string>    body    **参数解释**：
    可用区信息，创建3AZ集群时需传入3个不同可用区。
    **约束限制**：
    不涉及。
    **取值范围**：
    获取方法请参见[查询可用区列表接口](ListAvailabilityZones.xml)。
    **默认取值**：
    不涉及。
  --cluster.crypt_algorithm
    optional    string    body    **参数解释**：
    KMS加密算法。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.datastore_version
    optional    string    body    **参数解释**：
    集群版本。选择的版本必须是该规格支持的版本。
    **约束限制**：
    不涉及。
    **取值范围**：
    支持的版本范围可以通过 [查询规格信息](ListNodeTypes.xml) 接口查询规格支持的版本进而确定。
    **默认取值**：
    不涉及。
  --cluster.db_name
    optional    string    body    **参数解释**：
    管理员用户名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    只能由小写字母、数字或下划线组成。
    必须由小写字母或下划线开头。
    长度为1~63个字符。
    用户名不能为DWS数据库的关键字。
    **默认取值**：
    不涉及。
  --cluster.db_password
    optional    string    body    **参数解释**：
    管理员用户密码。
    **约束限制**：
    不涉及。
    **取值范围**：
    12~32个字符；
    至少包含以下字符中的3种：大写字母、小写字母、数字和特殊字符（~!?,.:;-_(){}[]/<>@#%^&*+|\=）。
    不能与用户名或倒序的用户名相同。
    **默认取值**：
    不涉及。
  --cluster.db_port
    optional    integer    body    **参数解释**：
    集群数据库端口。
    **约束限制**：
    不涉及。
    **取值范围**：
    8000~30000
    **默认取值**：
    8000
  --cluster.dss_pool_id
    optional    string    body    **参数解释**：
    专属存储池ID，一般不需要填写。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --cluster.enterprise_project_id
    optional    string    body    **参数解释**：
    企业项目ID，对集群指定企业项目。如果未指定，则使用默认企业项目“default”的ID，即0。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    0
  --cluster.flavor
    optional    string    body    **参数解释**：
    集群规格编码。
    **约束限制**：
    不涉及。
    **取值范围**：
    请参见集群规格接口返回的规格编码。
    **默认取值**：
    不涉及。
  --cluster.ipv6_enable
    optional    boolean    body    **参数解释**：
    指定网络协议类型，表明是否支持IPv6，默认不使用IPv6。使用ipv6时必须所选择的子网也支持ipv6。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.master_key_id
    optional    string    body    **参数解释**：
    KMS密钥ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.master_key_name
    optional    string    body    **参数解释**：
    KMS密钥名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.name
    optional    string    body    **参数解释**：
    集群名称，要求唯一性。
    **约束限制**：
    不涉及。
    **取值范围**：
    要求唯一性，必须以字母开头并只包含字母、数字、中划线或下划线，长度为4~64个字符。
    **默认取值**：
    不涉及。
  --cluster.num_cn
    optional    integer    body    **参数解释**：
    集群CN数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    取值范围为2~集群节点数，最大值为20，默认值为3。
    **默认取值**：
    不涉及。
  --cluster.num_node
    optional    integer    body    **参数解释**：
    集群节点数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    集群模式取值范围为3~256。
    **默认取值**：
    不涉及。
  --cluster.public_ip.band_width
    optional    integer    body    **参数解释**：
    弹性公网IP的带宽。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --cluster.public_ip.eip_address
    optional    string    body    **参数解释**：
    弹性公网IP的地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --cluster.public_ip.eip_id
    optional    string    body    **参数解释**：
    弹性公网IP的id。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --cluster.public_ip.error_message
    optional    string    body    **参数解释**：
    弹性公网IP的错误码。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --cluster.public_ip.ip_type
    optional    string    body    **参数解释**：
    弹性公网IP的类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --cluster.public_ip.public_bind_type
    optional    string    body    **参数解释**：
    弹性IP绑定类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - auto_assign：自动绑定。
    - not_use：暂未使用。
    - bind_existing ：使用已有。
    
    **默认取值**：
    null
  --cluster.public_ip.status
    optional    string    body    **参数解释**：
    弹性公网IP的状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
  --cluster.security_group_id
    optional    string    body    **参数解释**：
    指定安全组ID，用于集群网络配置。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.subnet_id
    optional    string    body    **参数解释**：
    指定子网ID，用于集群网络配置。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.tags.[N].key
    optional    string    body    **参数解释**：
    标签的键。
    **约束限制**：
    不涉及。
    **取值范围**：
    - 输入标签键的最大长度为128个unicode字符，不能为空字符串，且首尾字符不能为空格；
    - 不能包含“=”,“*”,“<”,“>”,“\\”,“,”,“|”,“/”；
    - 只能包含大写字母（A-Z）、小写字母（a-z）、数字（0-9）和特殊字符（中划线-、下划线_）以及中文字符；
    
    **默认取值**：
    不涉及。
  --cluster.tags.[N].value
    optional    string    body    **参数解释**：
    标签的值。
    **约束限制**：
    不涉及。
    **取值范围**：
    - 输入标签值的最大长度为256个字符，首尾字符不能为空格，可以为空字符串。
    - 不能包含“=”,“*”,“<”,“>”,“\\”,“,”,“|”,“/”。
    - 只能包含大写字母（A-Z）、小写字母（a-z）、数字（0-9）和特殊字符（中划线-、下划线_）以及中文字符。
    
    **默认取值**：
    不涉及。
  --cluster.volume.capacity
    optional    integer    body    **参数解释**：
    磁盘容量，单位：GB。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster.volume.iops
    optional    integer    body    **参数解释**：
    ESSD2磁盘IOPS值。
     **约束限制**：
    仅磁盘类型为ESSD2时必填。
    **取值范围**：
    100~256000
    **默认取值**：
    不涉及。
  --cluster.volume.volume
    optional    string    body    **参数解释**：
    磁盘名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    - SSD：超高IO
    - SAS：高IO
    - SATA：普通IO
    
    **默认取值**：
    不涉及。
  --cluster.vpc_id
    optional    string    body    **参数解释**：
    指定虚拟私有云ID，用于集群网络配置。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DWS CreateClusterV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS CreateClusterV2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cluster": {
      "availability_zones": [
        {}
      ],
      "crypt_algorithm": "string",
      "datastore_version": "string",
      "db_name": "string",
      "db_password": "string",
      "db_port": 0,
      "dss_pool_id": "string",
      "enterprise_project_id": "string",
      "flavor": "string",
      "ipv6_enable": true,
      "master_key_id": "string",
      "master_key_name": "string",
      "name": "string",
      "num_cn": 0,
      "num_node": 0,
      "public_ip": {
        "band_width": 0,
        "eip_address": "string",
        "eip_id": "string",
        "error_message": "string",
        "ip_type": "string",
        "public_bind_type": "auto_assign",
        "status": "string"
      },
      "security_group_id": "string",
      "subnet_id": "string",
      "tags": [
        {
          "key": "Flower",
          "value": "rose"
        }
      ],
      "volume": {
        "capacity": 0,
        "iops": 0,
        "volume": "string"
      },
      "vpc_id": "string"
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
hcloud DWS CreateClusterV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cluster.id
    string    **参数解释**：
    集群ID。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster": {
    "id": "7d85f602-a948-4a30-afd4-e84f47471c15"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
