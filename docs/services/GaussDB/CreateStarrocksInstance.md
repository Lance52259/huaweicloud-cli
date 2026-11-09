# CreateStarrocksInstance

创建StarRocks实例。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/starrocks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    TaurusDB数据库实例ID，严格匹配UUID规则。
  --az_code
    required    string    body    可用区代码。
  --az_mode
    required    string    body    可用区类型。
    当前仅支持single。
  --be_count
    required    integer    body    BE节点数。
    - 单机时固定为1
    - 集群时取值[3, 10]
  --be_flavor_id
    required    string    body    BE节点规格ID。使用可通过查询HTAP规格响应消息中的“id”。
  --be_volume.capacity_in_gb
    required    integer    body    磁盘容量，单位GB
    增长的步长：10GB。
  --be_volume.io_type
    required    string    body    磁盘类型。通过查询HTAP引擎资源返回消息获取。
  --db_root_pwd
    required    string    body    数据库密码。
    
    取值范围：至少包含以下字符的三种：大小写字母、数字和特殊符号~!@#$%^*-_=+?,()&|.，长度8~32个字符。 建议您输入高强度密码，以提高安全性，防止出现密码被暴力破解等安全风险。如果您输入弱密码，系统会自动判定密码非法。
  --engine.type
    required    string    body    引擎类型。仅支持star-rocks。
  --engine.version
    required    string    body    引擎大版本号。
  --fe_count
    required    integer    body    FE节点数。
    - 单机时固定为1
    - 集群时取值[3, 10]
  --fe_flavor_id
    required    string    body    FE节点规格ID。使用可通过查询HTAP规格响应消息中的“id”。
  --fe_volume.capacity_in_gb
    required    integer    body    磁盘容量，单位GB
    增长的步长：10GB。
  --fe_volume.io_type
    required    string    body    磁盘类型。通过查询HTAP引擎资源返回消息获取。
  --ha.mode
    required    string    body    部署模式。
  --name
    required    string    body    实例名称。同一租户下，同类型的实例名可重名。
    
    取值范围：最小为4个字符，最大为64个字符且不超过64个字节，必须以字母开头，区分大小写，可以包含字母、数字、中划线、下划线，不能包含其他特殊字符。不支持中文名。
  --tags_info.sys_tags.[N].key
    required    string    body    标签键。
  --tags_info.sys_tags.[N].value
    required    string    body    标签值。
  --pay_info.is_auto_renew
    optional    string    body    包周期是否自动续费。包周期场景必填。
    取值范围：
    - 1：自动续费
    - 0：不自动续费
  --pay_info.pay_model
    optional    string    body    计费模式，默认0。包周期场景必填。
    取值范围：
    - 0：按需计费
    - 1：包周期
  --pay_info.period
    optional    string    body    包周期周期。包周期场景必填。
  --pay_info.period_type
    optional    string    body    包周期周期类型。包周期场景必填。
    取值范围：
    - 2：包月
    - 3：包年
  --region_code
    optional    string    body    可用区。包周期场景必填。
  --security_group_id
    optional    string    body    实例安全组ID。默认与Taurus安全组ID一致。
  --time_zone
    optional    string    body    时区。默认时区为UTC+08:00。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB CreateStarrocksInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CreateStarrocksInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "az_code": "cn-southwest-244c",
    "az_mode": "single",
    "be_count": 1,
    "be_flavor_id": "b44cfde6-d250-313c-8d7a-cd216f071658",
    "be_volume": {
      "capacity_in_gb": 0,
      "io_type": "string"
    },
    "db_root_pwd": "Test@123!",
    "engine": {
      "type": "star-rocks",
      "version": 1
    },
    "fe_count": 1,
    "fe_flavor_id": "b44cfde6-d250-313c-8d7a-cd216f071658",
    "fe_volume": {
      "capacity_in_gb": 50,
      "io_type": "SSD"
    },
    "ha": {
      "mode": "Single"
    },
    "name": "htap-eca5",
    "pay_info": {
      "is_auto_renew": "string",
      "pay_model": "string",
      "period": "string",
      "period_type": "string"
    },
    "region_code": "string",
    "security_group_id": "f8c849b1-56c1-4aab-a455-f4748df71ff1",
    "tags_info": {
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": 0
        }
      ]
    },
    "time_zone": "UTC+08:00"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB CreateStarrocksInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  instance.id
    string    StarRocks实例ID，严格匹配UUID规则。
  instance.az_code
    string    可用区码。
  instance.az_mode
    string    可用区模式。
    
    取值范围：
    
    single：单可用区。
    
    multi：多可用区。
  instance.name
    string    实例名称。
  instance.engine.type
    string    引擎类型。
  instance.engine.version
    string    引擎大版本号。
  instance.vpc_id
    string    虚拟私有云ID。
  instance.security_group_id
    string    安全组ID。
  instance.sub_net_id
    string    子网ID。
  instance.db_user
    string    数据库用户。默认root。
  instance.port
    integer    数据库端口号。默认3306。
  instance.ha_mode
    string    部署模式。
  instance.pay_info.pay_model
    string    计费模式。
    - 0：按需计费
    - 1：包周期
    
    StarRocks实例当前只支持按需计费，默认值为0
  instance.pay_info.order_id
    string    包周期计费ID。
  instance.pay_info.period
    string    包周期周期。
  instance.pay_info.period_type
    string    包周期周期类型。
  instance.pay_info.is_auto_renew
    string    包周期是否自动续费。
  instance.enable_ssl
    boolean    SSL开关。
  instance.status
    string    实例状态。
  instance.region
    string    实例所在区域。
  instance.tags_info.tags.[N].key
    string    标签键。
  instance.tags_info.tags.[N].value
    string    标签值。
  instance.tags_info.sys_tags.[N].key
    string    标签键。
  instance.tags_info.sys_tags.[N].value
    string    标签值。
  job_id
    string    工作流ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "instance": {
    "az_code": "cn-southwest-244b",
    "az_mode": "single",
    "db_user": "root",
    "enable_ssl": false,
    "engine": {
      "type": "star-rocks",
      "version": "3.1"
    },
    "ha_mode": "Single",
    "id": "590031445ef845bb912d7fc8243db80cin17",
    "name": "htap-ff64",
    "pay_info": {
      "is_auto_renew": null,
      "order_id": null,
      "pay_model": "0",
      "period": null,
      "period_type": null
    },
    "port": 3306,
    "region": "cn-southwest-244",
    "security_group_id": "967a0ac2-3cae-4e57-a49a-d0f6ff07dcc1",
    "status": "creating",
    "sub_net_id": "2ce0bc80-bfc5-4d5e-9b78-a7f91572e03b",
    "tags_info": {
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "0"
        }
      ],
      "tags": []
    },
    "vpc_id": "d5a1a29b-1476-490f-9682-c1a59593e7b0"
  },
  "job_id": "cf0b7506-1505-450f-9d95-ce9d93b6b5c3"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
