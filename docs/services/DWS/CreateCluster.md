# CreateCluster

该接口用于创建集群。建议使用新的v2接口，此接口仅保证现有功能，新功能新特性不再新增。
集群必须要运行在VPC之内，创建集群前，您需要先创建VPC，并获取VPC和子网的id。
该接口为异步接口，创建集群需要10～15分钟。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/clusters`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster.name
    required    string    body    **参数解释**：
    集群名称。
    **约束限制**：
    要求唯一性，必须以字母开头并只包含字母、数字、中划线或下划线，长度为4~64个字符。
    **取值范围**：
    4~64个字符。
    **默认取值**：
    8000
  --cluster.node_type
    required    string    body    **参数解释**：
    节点规格名称
    **取值范围**：
    集群规格详情请参见[数据仓库规格](https://support.huaweicloud.com/productdesc-dws/dws_01_00018.html)。
  --cluster.number_of_node
    required    integer    body    **参数解释**：
    节点数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    集群模式取值范围为3~256。
    **默认取值**：
    不涉及。
  --cluster.security_group_id
    required    string    body    **参数解释**：
    指定安全组ID，用于集群网络配置。
    **约束限制**：
    不涉及。
    **取值范围**：
    参数非空时必须是有效的安全组ID。参数为空时将自动创建安全组。
    **默认取值**：
    null
  --cluster.subnet_id
    required    string    body    **参数解释**：
    指定子网ID，用于集群网络配置。
    **约束限制**：
    不涉及。
    **取值范围**：
    必须是虚拟私有云ID下的某个子网。
    **默认取值**：
    不涉及。
  --cluster.user_name
    required    string    body    **参数解释**：
    DWS集群管理员用户名。
    **约束限制**：
    - 只能由小写字母、数字或下划线组成。
    - 必须由小写字母或下划线开头。
    - 长度为1~63个字符。
    - 用户名不能为DWS数据库的关键字。  
    **取值范围**：
    1~63个字符；
    **默认取值**：
    dbadmin
  --cluster.user_pwd
    required    string    body    **参数解释**：
    DWS集群管理员密码。
    **约束限制**：
    不涉及。
    **取值范围**：
    12~32个字符；
    至少包含以下字符的3种：大写字母、小写字母、数字和特殊字符(~!?,.:;_(){}[]/<>@#%^&*+|\\=-)；
    不能与用户名或倒序的用户名相同；
    **默认取值**：
    不涉及。
  --cluster.vpc_id
    required    string    body    **参数解释**：
    指定虚拟私有云ID，用于集群网络配置。
    **约束限制**：
    不涉及。
    **取值范围**：
    必须是有效的虚拟私有云ID。
    **默认取值**：
    不涉及。
  --cluster.availability_zone
    optional    string    body    **参数解释**：
    配置集群可用区。
    **约束限制**：
    不涉及。
    **取值范围**：
    必须是当前局点下状态有效且当前用户可见的可用区编码。
    **默认取值**：
    查询可用区时第一个可用的可用区编码。
  --cluster.enterprise_project_id
    optional    string    body    **参数解释**：
    企业项目ID，对集群指定企业项目。如果未指定，则使用默认企业项目“default”的ID，即0。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    0
  --cluster.number_of_cn
    optional    integer    body    **参数解释**：
    CN部署量。
    **约束限制**：
    不涉及。
    **取值范围**：
    2~集群节点数，最大值为20。
    **默认取值**：
    默认值为3。
  --cluster.port
    optional    integer    body    **参数解释**：
    集群数据库端口。
    **约束限制**：
    不涉及。
    **取值范围**：
    8000~30000
    **默认取值**：
    8000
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
  --cluster.tags.key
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
  --cluster.tags.value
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
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DWS CreateCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS CreateCluster --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cluster": {
      "availability_zone": "string",
      "enterprise_project_id": "string",
      "name": "string",
      "node_type": "string",
      "number_of_cn": 3,
      "number_of_node": 0,
      "port": 8000,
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
      "tags": {
        "key": "Flower",
        "value": "rose"
      },
      "user_name": "dbadmin",
      "user_pwd": "string",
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
hcloud DWS CreateCluster --cli-profile=profileName --cli-jsonInput=request.json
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
