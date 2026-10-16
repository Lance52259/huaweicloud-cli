# ListGaussMySqlInstanceDetailInfoUnifyStatus

批量查询实例详情。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/instances/details`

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
  --instance_ids
    required    string    query    实例ID，严格匹配UUID规则。最多同时输入20个实例ID，用英文逗号分隔。
```

## 请求示例

```bash
hcloud GaussDB ListGaussMySqlInstanceDetailInfoUnifyStatus --cli-profile=profileName --project_id=value --instance_ids=value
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
  instances.[N].project_id
    string    租户在某一Region下的project ID。
  instances.[N].status
    string    实例状态。
    
    取值：
    - 值为“creating”，表示实例正在创建。
    - 值为“normal”，表示实例正常。
    - 值为“abnormal”，表示实例异常。
    - 值为“createfail”，表示实例创建失败。
  instances.[N].port
    string    数据库端口号。
  instances.[N].alias
    string    实例备注
  instances.[N].type
    string    实例类型，取Cluster”。
  instances.[N].charge_info.charge_mode
    string    计费模式。
  instances.[N].charge_info.order_id
    string    订单号。
  instances.[N].node_count
    integer    节点个数。
  instances.[N].datastore.type
    string    数据库引擎，现在只支持gaussdb-mysql。
  instances.[N].datastore.version
    string    兼容的开源数据库版本号，返回三位开源版本号。
  instances.[N].datastore.kernel_version
    string    数据库内核版本
  instances.[N].backup_used_space
    number    备份空间使用大小，单位为GB。
  instances.[N].created
    string    创建时间，格式为"yyyy-mm-ddThh:mm:ssZ"。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  instances.[N].updated
    string    更新时间，格式与"created"字段对应格式完全相同。
  instances.[N].private_write_ips.[N]
    array<string>    实例的写内网IP地址。
  instances.[N].private_dns_names.[N]
    array<string>    实例内网域名列表。实例创建成功后，需要手动申请内网域名，否则查询内网域名为空。
  instances.[N].public_ips
    string    实例的公网IP地址。
  instances.[N].db_user_name
    string    默认用户名。
  instances.[N].vpc_id
    string    虚拟私有云ID。
  instances.[N].subnet_id
    string    子网的网络ID信息。
  instances.[N].security_group_id
    string    安全组ID。
  instances.[N].configuration_id
    string    实例创建的模板ID，或者应用到实例的最新参数组模板ID。
  instances.[N].backup_strategy.start_time
    string    自动备份开始时间段。自动备份将在该时间一个小时内触发。
    
    取值范围：非空，格式必须为hh:mm-HH:MM且有效，当前时间指UTC时间。
    
    1. HH取值必须比hh大1。
    2. mm和MM取值必须相同，且取值必须为00。
  instances.[N].backup_strategy.keep_days
    string    自动备份保留天数，取值范围：1-732
  instances.[N].nodes.[N].id
    string    实例ID。
  instances.[N].nodes.[N].name
    string    节点名称。
  instances.[N].nodes.[N].type
    string    节点类型，master或slave。
  instances.[N].nodes.[N].status
    string    节点状态。
  instances.[N].nodes.[N].port
    integer    数据库端口号。
  instances.[N].nodes.[N].private_read_ips.[N]
    array<string>    节点的读内网地址。
  instances.[N].nodes.[N].volume.type
    string    磁盘类型。
  instances.[N].nodes.[N].volume.used
    string    已使用磁盘大小，单位GB。
  instances.[N].nodes.[N].volume.size
    integer    包周期购买的存储空间大小，单位GB。
  instances.[N].nodes.[N].az_code
    string    可用区。
  instances.[N].nodes.[N].region_code
    string    实例所在的区域。
  instances.[N].nodes.[N].created
    string    创建时间，格式为"yyyy-mm-ddThh:mm:ssZ"。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。说明：创建时返回值为空，数据库实例创建成功后该值不为空。
  instances.[N].nodes.[N].updated
    string    更新时间，格式与"created"字段对应格式完全相同。说明：创建时返回值为空，数据库实例创建成功后该值不为空。
  instances.[N].nodes.[N].flavor_id
    string    规格ID。
  instances.[N].nodes.[N].flavor_ref
    string    规格码。
  instances.[N].nodes.[N].max_connections
    string    允许的最大连接数。
  instances.[N].nodes.[N].vcpus
    string    CPU核数。
  instances.[N].nodes.[N].ram
    string    内存大小，单位为GB。
  instances.[N].nodes.[N].need_restart
    boolean    是否需要重启使修改的参数生效。
  instances.[N].nodes.[N].priority
    integer    主备倒换优先级。
  instances.[N].enterprise_project_id
    string    企业项目ID。
  instances.[N].time_zone
    string    时区。
  instances.[N].az_mode
    string    可用区模式。
    
    取值范围：
    - single：单可用区。
    - multi：多可用区。
  instances.[N].master_az_code
    string    主可用区。
  instances.[N].maintenance_window
    string    可维护时间窗，为UTC时间。
  instances.[N].tags.[N].key
    string    标签键。最大长度36个unicode字符。key不能为空或者空字符串，不能为空格。
    
    字符集：A-Z，a-z ，0-9，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  instances.[N].tags.[N].value
    string    标签值。最大长度43个unicode字符。可以为空字符串。
    
    字符集：A-Z，a-z ，0-9，‘.’，‘-’，‘_’，UNICODE字符（\u4E00-\u9FFF）。
  instances.[N].dedicated_resource_id
    string    专属资源池ID，只有数据库实例属于专属资源池才会返回该参数。
  instances.[N].proxies.[N].pool_id
    string    Proxy实例ID。
  instances.[N].proxies.[N].name
    string    Proxy实例名称。
  instances.[N].proxies.[N].address
    string    Proxy读写分离地址。
  instances.[N].tde_info.enable_tde
    boolean    是否打开透明加密功能。
  instances.[N].tde_info.encryption_type
    string    透明加密算法，支持AES256、SM4加密算法。
  instances.[N].eos_tag
    boolean    **参数解释**：
    
    当前内核版本是否EOS。
    
    **取值范围**：
    
    - true：版本EOS。
    - false：版本正常维护。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "alias": "",
      "az_mode": "single",
      "backup_strategy": {
        "keep_days": 7,
        "start_time": "19:00-20:00"
      },
      "backup_used_space": 0.24,
      "charge_info": {
        "charge_mode": "postPaid",
        "order_id": ""
      },
      "configuration_id": "53570e0de54e40c5a15f331aa5sd2176pr07",
      "created": "2022-07-14T16:26:58+0800",
      "datastore": {
        "kernel_version": "2.0.29.1",
        "type": "gaussdb-mysql",
        "version": "8.0"
      },
      "db_user_name": "root",
      "dedicated_resource_id": "",
      "enterprise_project_id": 0,
      "id": "11684a0e59e94bceba7880d58cfb07b5in07",
      "maintenance_window": "18:00-22:00",
      "master_az_code": "az1",
      "name": "gaussdb-mysql-instance01",
      "node_count": 2,
      "nodes": [
        {
          "az_code": "az1xahz",
          "created": "2022-07-14T16:26:58+0800",
          "flavor_id": "3169caaf-6c2f-41d5-aadd-c8fc3d83597e",
          "flavor_ref": "gaussdb.mysql.xlarge.arm.4",
          "id": "799a0f2fa49a4151bf9f7063c1fbba36no07",
          "max_connections": 1500,
          "name": "gauss-d616-lb07_node01",
          "need_restart": false,
          "port": 3306,
          "priority": 1,
          "private_read_ips": [
            "192.168.0.163"
          ],
          "ram": 4,
          "region_code": "cn-xianhz-1",
          "status": "normal",
          "type": "master",
          "updated": "2022-07-18T09:24:18+0800",
          "vcpus": 1,
          "volume": {
            "type": "POOL",
            "used": 0.07
          }
        },
        {
          "az_code": "az1xahz",
          "created": "2022-07-14T16:26:58+0800",
          "flavor_id": "3169caaf-6c2f-41d5-aadd-c8fc3d83597e",
          "flavor_ref": "gaussdb.mysql.xlarge.arm.4",
          "id": "799a0f2fa49a4151bf9f7063c1fbba35no07",
          "max_connections": 1500,
          "name": "gauss-d616-lb07_node02",
          "need_restart": false,
          "port": 3306,
          "priority": 1,
          "private_read_ips": [
            "192.168.0.162"
          ],
          "ram": 4,
          "region_code": "cn-xianhz-1",
          "status": "normal",
          "type": "slave",
          "updated": "2022-07-18T09:36:18+0800",
          "vcpus": 1,
          "volume": {
            "type": "POOL",
            "used": 0.07
          }
        }
      ],
      "port": 3306,
      "private_dns_names": [
        "11684a0e59e94bceba7880d58cfb07b5in07.internal.cn-xianhz-1.gaussdbformysql.myhuaweicloud.com"
      ],
      "private_write_ips": [
        "192.168.0.142"
      ],
      "project_id": "3cedfc54-b105-4652-a4e0-847b11576628",
      "proxies": [
        {
          "address": "192.168.10.76",
          "name": "proxy-name",
          "pool_id": "dab1cfc5150c4d1ca0e8c6596bfc0d8cpo01"
        }
      ],
      "public_ips": "10.154.219.187",
      "security_group_id": "fc577a1a-f202-424a-977f-24faec3fdd55",
      "status": "normal",
      "subnet_id": "c1cfa53c-65d3-431e-8552-326bf310c7ad",
      "tags": [],
      "time_zone": "UTC+08:00",
      "type": "Cluster",
      "updated": "2022-07-18T14:20:33+0800",
      "vpc_id": "3cedfc54-b105-4652-a4e0-847b11576b58"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
