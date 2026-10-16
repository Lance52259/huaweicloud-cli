# CreateClickHouseInstance

创建实例。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/clickhouse`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    TaurusDB实例ID，严格匹配UUID规则。
  --az_code
    required    string    body    可用区码。
    
    当ha中mode为Ha时，需要填写多个可用区，用"," 分隔。例如：cn-southwest-244b,cn-southwest-244a
  --az_mode
    required    string    body    可用区类型。
    取值范围：
    - single：单可用区
    - double：多可用区
  --db_root_pwd
    required    string    body    root账户密码。
    - 8~32个字符
    - 包含大写字母、小写字母、数字或特殊字符(~ ! @ # % ^ * - _ = + ? ,)中的三种
  --engine.type
    required    string    body    数据库引擎类型，现在只支持click-house。
  --engine.version
    required    string    body    数据库版本，可通过“HTAP查询引擎信息”获取。
    一位数的大版本号。
  --flavor_id
    required    string    body    节点规格ID，可通过“HTAP查询规格信息”获取。
  --ha.mode
    required    string    body    部署模式。
    取值范围：
    - Single：单机
    - Ha：主备
  --name
    required    string    body    ClickHouse实例名称。
    - 4位到64位之间
    - 必须以字母开头，可以包含字母、数字、中划线或下划线
    - 不能包含其他特殊字符
  --tags_info.sys_tags.[N].key
    required    string    body    标签键。
  --tags_info.sys_tags.[N].value
    required    string    body    标签值。
  --volume.capacity_in_gb
    required    integer    body    磁盘容量。取值范围：50GB~32000GB。
  --volume.io_type
    required    string    body    磁盘IO类型。
    取值范围：
    - SSD：超高IO
    - ESSD：极速型SSD
  --pay_info.is_auto_renew
    optional    integer    body    包周期是否自动续费。
    取值范围：
    - 1：自动续费
    - 0：不自动续费
  --pay_info.order_id
    optional    string    body    包周期计费ID。
  --pay_info.pay_model
    optional    string    body    计费模式，默认0。
    取值范围：
    - 0：按需计费
    - 1：包周期
  --pay_info.period
    optional    integer    body    包周期周期。
  --pay_info.period_type
    optional    integer    body    包周期周期类型。
    取值范围：
    - 2：包月
    - 3：包年
  --time_zone
    optional    string    body    时区。默认为所属TaurusDB实例时区。
```

## 请求示例

1. 执行 `hcloud GaussDB CreateClickHouseInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CreateClickHouseInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "az_code": "value",
    "az_mode": "value",
    "db_root_pwd": "value",
    "engine": {
      "type": "value",
      "version": "value"
    },
    "flavor_id": "value",
    "ha": {
      "mode": "value"
    },
    "name": "value",
    "pay_info": {
      "is_auto_renew": 1,
      "order_id": "value",
      "pay_model": "value",
      "period": 1,
      "period_type": 1
    },
    "tags_info": {
      "sys_tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    },
    "time_zone": "value",
    "volume": {
      "capacity_in_gb": 1,
      "io_type": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CreateClickHouseInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  instance.id
    string    实例ID。
  instance.az_code
    string    可用区。
  instance.az_mode
    string    可用区模式。
    取值范围：
    - single：单可用区
    - double：多可用区
  instance.name
    string    实例名。
  instance.engine.type
    string    数据库引擎类型，现在只支持click-house。
  instance.engine.version
    string    数据库版本，可通过“HTAP查询引擎信息”获取。
    一位数的大版本号。
  instance.vpc_id
    string    虚拟私有云ID。
  instance.security_group_id
    string    安全组ID。
  instance.subnet_id
    string    子网ID。
  instance.db_user
    string    数据库用户。
  instance.port
    integer    数据库端口。取值范围：0~65535。
  instance.ha_mode
    string    部署模式。
    取值范围：
    - Single：单机
    - Ha：主备
  instance.pay_info.pay_model
    string    计费模式。默认0。
    取值范围：
    - 0：按需计费
    - 1：包周期
  instance.pay_info.order_id
    string    包周期计费ID。
  instance.pay_info.period
    string    包周期周期。
  instance.pay_info.period_type
    string    包周期周期类型。
    取值范围：
    - 2：包月
    - 3：包年
  instance.pay_info.is_auto_renew
    string    包周期是否自动续费。
    取值范围：
    - 1：自动续费
    - 0：不自动续费
  instance.ssl_option
    boolean    SSL开关。
  instance.status
    string    实例状态。
    取值范围：
    - creating：创建
    - normal：正常
    - abnormal：异常
    - createfailed：创建失败
    - deleted：已删除
  instance.region
    string    实例所在区。
  instance.tags_info.tags.[N].key
    string    标签键。
  instance.tags_info.tags.[N].value
    string    标签值。
  instance.tags_info.sys_tags.[N].key
    string    标签键。
  instance.tags_info.sys_tags.[N].value
    string    标签值。
  job_id
    string    工作ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
"{\n    \"instance\": {\n        \"id\": \"2cdec02d8c4a4c88aecae08684dd8076in16\",\n        \"az_code\": \"cn-southwest-244a\",\n        \"az_mode\": \"double\",\n        \"name\": \"htap-cfd5\",\n        \"engine\": {\n            \"type\": \"click-house\",\n            \"version\": \"1\"\n        },\n        \"vpc_id\": \"467f1291-994f-4d3a-9db6-d4c563218df5\",\n        \"security_group_id\": \"3dc780b1-9d92-4850-9b98-be248e1b5962\",\n        \"subnet_id\": \"d99cd68c-0067-436d-869e-d32e902d0074\",\n        \"db_user\": \"root\",\n        \"port\": null,\n        \"ha_mode\": \"Single\"\n        \"pay_info\": {\n            \"pay_model\": \"0\",\n            \"order_id\": null,\n            \"period\": null,\n            \"period_type\": null,\n            \"is_auto_renew\": null,\n        },\n        \"ssl_option\": false,      \n        \"status\": \"creating\",\n        \"region\": \"cn-southwest-244\",\n        \"tags_info\": {\n            \"tags\": [],\n            \"sys_tags\": [\n                {\n                    \"key\": \"_sys_enterprise_project_id\",\n                    \"value\": \"0\"\n                }\n            ]\n        }\n    },\n    \"job_id\": \"76078f0b-5162-45c8-b95f-4c1afd37536c\",\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
