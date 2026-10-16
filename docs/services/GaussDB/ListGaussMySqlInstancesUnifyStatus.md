# ListGaussMySqlInstancesUnifyStatus

根据指定条件查询实例列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/instances`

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
  --datastore_type
    optional    string    query    数据库类型，现在只支持gaussdb-mysql。
  --id
    optional    string    query    实例ID。
    “\*”为系统保留字符，如果id是以“\*”起始，表示按照“\*”后面的值模糊匹配，否则，按照id精确匹配查询。不能只传入“\*”。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --name
    optional    string    query    实例名称。
    
    “\*”为系统保留字符，如果name是以“\*”起始，表示按照“\*”后面的值模糊匹配，否则，按照name精确匹配查询。不能只传入“\*”。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --private_ip
    optional    string    query    读写内网IP地址。
  --proxy_ip
    optional    string    query    读写分离IP地址。
  --readonly_private_ip
    optional    string    query    读内网IP地址。
  --subnet_id
    optional    string    query    子网的网络ID信息。
  --tags
    optional    string    query    根据实例标签键值对进行查询。
    - {key}表示标签键。
    - {value}表示标签值。
    
    如果同时使用多个标签键值对进行查询，中间使用逗号分隔开，表示查询同时包含指定标签键值对的实例。key不能重复，key之间是与的关系。
  --type
    optional    string    query    按照实例类型查询。目前仅支持Cluster。
  --vpc_id
    optional    string    query    虚拟私有云ID。
```

## 请求示例

1. 执行 `hcloud GaussDB ListGaussMySqlInstancesUnifyStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListGaussMySqlInstancesUnifyStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "private_ip": "value",
    "proxy_ip": "value",
    "readonly_private_ip": "value",
    "subnet_id": "value",
    "tags": "value",
    "type": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud GaussDB ListGaussMySqlInstancesUnifyStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].id
    string    实例ID，严格匹配UUID规则。
  instances.[N].name
    string    创建的实例名称。
  instances.[N].status
    string    实例状态。
    
    取值：
    - 值为“creating”，表示实例正在创建。
    - 值为“normal”，表示实例正常。
    - 值为“abnormal”，表示实例异常。
    - 值为“createfail”，表示实例创建失败。
  instances.[N].private_ips.[N]
    array<string>    实例写内网IP地址列表。弹性云服务器创建成功后该值存在，其他情况下为空字列表。
  instances.[N].proxy_ips.[N]
    array<string>    实例读写分离IP地址列表。TaurusDB实例开启代理成功后该值存在，其他情况下为空列表。
  instances.[N].readonly_private_ips.[N]
    array<string>    实例读内网IP地址列表。弹性云服务器创建成功后该值存在，其他情况下为空列表。
  instances.[N].public_ips.[N]
    array<string>    实例外网IP地址列表。
  instances.[N].port
    string    数据库端口号。
  instances.[N].type
    string    实例类型，取值为“Cluster”。
  instances.[N].region
    string    实例所在区域。
  instances.[N].datastore.type
    string    数据库引擎，现在只支持gaussdb-mysql。
  instances.[N].datastore.version
    string    兼容的开源数据库版本号，返回三位开源版本号。
  instances.[N].datastore.kernel_version
    string    数据库内核版本
  instances.[N].created
    string    创建时间，格式为"yyyy-mm-ddThh:mm:ssZ"。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  instances.[N].updated
    string    更新时间，格式与"created"字段对应格式完全相同。
  instances.[N].db_user_name
    string    默认用户名。
  instances.[N].vpc_id
    string    虚拟私有云ID。
  instances.[N].subnet_id
    string    子网的网络ID信息。
  instances.[N].security_group_id
    string    安全组ID。
  instances.[N].flavor_ref
    string    规格码。
  instances.[N].flavor_info.vcpus
    string    CPU核数。
  instances.[N].flavor_info.ram
    string    内存大小，单位GB。
  instances.[N].volume.type
    string    磁盘类型。
  instances.[N].volume.size
    string    已使用磁盘大小，单位GB。
  instances.[N].backup_strategy.start_time
    string    自动备份开始时间段。自动备份将在该时间一个小时内触发。
    
    取值范围：非空，格式必须为hh:mm-HH:MM且有效，当前时间指UTC时间。
    
    1. HH取值必须比hh大1。
    2. mm和MM取值必须相同，且取值必须为00。
  instances.[N].backup_strategy.keep_days
    string    自动备份保留天数，取值范围：1-732
  instances.[N].enterprise_project_id
    string    企业项目ID。
  instances.[N].time_zone
    string    时区。
  instances.[N].charge_info.charge_mode
    string    计费模式。
    
    取值范围：
    
    - prePaid：预付费，即包年/包月。
    - postPaid：后付费，即按需付费。
  instances.[N].charge_info.period_type
    string    订购周期类型。
    
    取值范围：
    
    - month：包月。
    - year：包年。
    
    说明：“charge_mode”为“prePaid”时生效，且为必选值。
  instances.[N].charge_info.period_num
    integer    “charge_mode”为“prePaid”时生效，且为必选值，指定订购的时间。
    
    取值范围：
    
    当“period_type”为“month”时，取值为1~9。
    当“period_type”为“year”时，取值为1~3。
  instances.[N].charge_info.is_auto_renew
    string    创建包周期实例时可指定，表示是否自动续订，续订的周期和原周期相同，且续订时会自动支付。
    
    - true，为自动续订。
    - false，为不自动续订，默认该方式。
  instances.[N].charge_info.is_auto_pay
    string    创建包周期时可指定，表示是否自动从客户的账户中支付，此字段不影响自动续订的支付方式。
    
    - true，为自动支付，默认该方式。
    - false，为手动支付。
  instances.[N].dedicated_resource_id
    string    专属资源池ID，只有数据库实例属于专属资源池才会返回该参数。
  instances.[N].tags.[N].key
    string    标签键。
  instances.[N].tags.[N].value
    string    标签值。
  instances.[N].eos_tag
    boolean    **参数解释**：
    
    当前内核版本是否EOS。
    
    **取值范围**：
    
    - true：版本EOS。
    - false：版本正常维护。
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "19:00-20:00"
      },
      "charge_info": {
        "charge_mode": "postPaid"
      },
      "created": "2018-08-20T02:33:49_0800",
      "datastore": {
        "kernel_version": "2.0.29.1",
        "type": "gaussdb-mysql",
        "version": "8.0"
      },
      "db_user_name": "root",
      "enterprise_project_id": 0,
      "flavor_info": {
        "ram": 16,
        "vcpus": 8
      },
      "flavor_ref": "gaussdb.mysql.c3.small.4",
      "id": "61a4ea66210545909d74a05c27a7179ein07",
      "name": "gaussdb-mysql-instance01",
      "port": 3306,
      "private_ips": [
        "192.168.0.142"
      ],
      "proxy_ips": [
        "192.168.0.15"
      ],
      "readonly_private_ips": [
        "192.168.0.228",
        "192.168.0.165"
      ],
      "region": "cn-north-4",
      "security_group_id": "fc577a1a-f202-424a-977f-24faec3fdd55",
      "status": "normal",
      "subnet_id": "c1cfa53c-65d3-431e-8552-326bf310c7ad",
      "tags": [
        {
          "key": "taurusKey1",
          "value": "value1"
        }
      ],
      "time_zone": "UTC",
      "type": "Cluster",
      "updated": "2018-08-20T02:33:49_0800",
      "volume": {
        "size": 100,
        "type": "POOL"
      },
      "vpc_id": "3cedfc54-b105-4652-a4e0-847b11576b58"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
