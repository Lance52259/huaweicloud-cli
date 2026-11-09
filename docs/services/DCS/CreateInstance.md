# CreateInstance

创建缓存实例，该接口创建的缓存实例支持按需计费和包周期两种方式。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --az_codes.[N]
    required    array<string>    body    创建缓存节点到指定且有资源的可用区Code。创建缓存节点到指定且有资源的可用区Code。具体查询方法，请参考[查询可用区信息](https://support.huaweicloud.com/api-dcs/ListAvailableZones.html)，在查询时，请注意查看该可用区是否有资源。
    
    如果是创建主备、Proxy集群、Cluster集群实例，支持跨可用区部署，可以为备节点指定备可用区。在为节点指定可用区时，用逗号分隔开，具体请查看示例。
  --capacity
    required    number    body    缓存容量（G Byte）
    - Redis3.0：单机和主备类型实例取值：2、4、8、16、32、64。Proxy集群实例规格支持64、128、256、512和1024。
    - Redis4.0和Redis5.0：单机和主备类型实例取值：0.125、0.25、0.5、1、2、4、8、16、32、64。Cluster集群实例规格支持24、32、48、64、96、128、192、256、384、512、768、1024。
    - Memcached：单机和主备类型实例取值：2、4、8、16、32、64。
  --engine
    required    string    body    缓存引擎：Redis和Memcached。
  --name
    required    string    body    实例名称。
    
    由英文字符开头，只能由英文字母、数字、中划线和下划线组成。
    
    创建单个实例时，名称长度为4到64位的字符串。批量创建实例时，名称长度为4到56位的字符串，且实例名称格式为“自定义名称-n”，其中n从000开始，依次递增。例如，批量创建两个实例，自定义名称为dcs_demo，则两个实例的名称为dcs_demo-000和dcs_demo-001。
  --spec_code
    required    string    body    产品规格编码。具体查询方法如下：
    
    - 方法一：查询产品介绍中的[实例规格](https://support.huaweicloud.com/productdesc-dcs/dcs-pd-0522002.html)
    - 方法二：登录分布式缓存的控制台界面，点击购买缓存实例，查找对应的实例规格名称
    - 方法三：调用[查询产品规格](https://support.huaweicloud.com/api-dcs/ListFlavors.html)接口查询。
  --subnet_id
    required    string    body    子网的网络ID。
    
    获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)。
  --vpc_id
    required    string    body    虚拟私有云ID。
    
    获取方法如下：
      - 方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
      - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考[查询VPC列表](https://support.huaweicloud.com/api-vpc/vpc_api01_0003.html)。
  --access_user
    optional    string    body    当缓存类型为Redis时，则不需要设置，保持为空即可。
    
    当缓存引擎为Memcached，且“no_password_access”为“false”时才需要设置，表示通过密码认证访问缓存实例的认证用户名。
    
    由英文字符开头，只能由英文字母、数字、中划线和下划线组成，长度为1~64的字符。
    >
      - 当缓存引擎为Memcached时，该参数为可选项。
      - 当缓存引擎为Redis时，该参数不需要设置。
  --bss_param.charging_mode
    optional    string    body    功能说明：付费方式（预付费、按需付费；预付费，即包周期付费）。
    取值范围：
    - prePaid：预付费，即包年包月；
    - postPaid：后付费，即按需付费；
    默认值是postPaid。
    后付费的场景下，bss_param参数的其他字段都会被忽略。
  --bss_param.is_auto_pay
    optional    string    body    功能说明：下单订购后，是否自动从客户的账户中支付；默认是“不自动支付” 。
    
    取值范围：
    - true：是（自动支付，从账户余额自动扣费）
    - false：否（默认值，只提交订单不支付，需要客户手动去支付）
    
    约束：
    自动支付时，只能使用账户的现金支付；如果要使用代金券，请选择不自动支付，然后在用户费用中心，选择代金券支付。
    
    **如果没有设置成自动支付，即设置为false时，在创建实例之后，实例状态为“支付中”，用户必须在“费用中心 > 我的订单”，完成订单支付，否则订单一直在支付中，实例没有创建成功**。
  --bss_param.is_auto_renew
    optional    string    body    当选择包年包月时，该字段为必选，表示是否自动续订资源。
    取值范围：
    - false：不自动续订；
    - true：自动续订；
    默认值为：false
    约束：
    如果设置为自动续订，到期后，会自动续订一个月（自动续订时间后续可能会变化），详情可联系客服咨询。
  --bss_param.period_num
    optional    integer    body    功能说明：订购周期数
    取值范围：(后续会随运营策略变化)
    - period_type为month时，为[1,9]，
    - period_type为year时，为[1,3]
    
    约束：同period_type约束。
  --bss_param.period_type
    optional    string    body    当选择包年包月时，该字段为必选，表示订购资源的周期类型。
    
    取值范围如下：
    - month：表示包月
    - year：表示包年
  --description
    optional    string    body    实例的描述信息。
    
    长度不超过1024的字符串。
    > \与"在json报文中属于特殊字符，如果参数值中需要显示\或者"字符，请在字符前增加转义字符\，比如\\或者\"。
  --enable_publicip
    optional    boolean    body    Redis缓存实例是否开启公网访问功能。
    - true：开启
    - false：不开启
  --enable_ssl
    optional    boolean    body    Redis缓存实例开启公网访问功能时，是否选择支持ssl。
    - true：开启
    - false：不开启
  --engine_version
    optional    string    body    缓存版本。
    当缓存引擎为Redis时，取值为4.0及以上。
  --enterprise_project_id
    optional    string    body    企业项目ID。
  --enterprise_project_name
    optional    string    body    企业项目名称。
  --instance_backup_policy.backup_type
    optional    string    body    备份类型。
    - auto：自动备份
    - manual：手动备份
  --instance_backup_policy.periodical_backup_plan.backup_at.[N]
    optional    array<integer>    body    每周的周几开始备份，取值1-7，1代表周一，7代表周日。
  --instance_backup_policy.periodical_backup_plan.begin_at
    optional    string    body    备份执行时间，“00:00-01:00”代表0点开始执行备份。
  --instance_backup_policy.periodical_backup_plan.period_type
    optional    string    body    备份周期类型，目前支持“weekly”。
  --instance_backup_policy.periodical_backup_plan.timezone_offset
    optional    string    body    备份的时区。取值为-1200 ~+1200之间的时区。若为空则默认使用DCS-Server节点的当前时区。
  --instance_backup_policy.save_days
    optional    integer    body    当backup_type设置为auto时，该参数为必填。
    保留天数，单位：天，取值范围：1-7。
  --instance_num
    optional    integer    body    表示批量创建缓存实例时，购买的实例个数。仅Redis和Memcached实例支持批量创建。
    
    默认值：1
    
    取值范围：1-100
  --maintain_begin
    optional    string    body    维护时间窗开始时间，为UTC时间，格式为HH:mm:ss
    - 维护时间窗开始和结束时间必须为指定的时间段，可参考[查询维护时间窗时间段](https://support.huaweicloud.com/api-dcs/ListMaintenanceWindows.html)获取。
    - 开始时间必须为22:00:00、02:00:00、06:00:00、10:00:00、14:00:00和18:00:00。
    - 该参数不能单独为空，若该值为空，则结束时间也为空。系统分配一个默认开始时间02:00:00。
  --maintain_end
    optional    string    body    维护时间窗结束时间，为UTC时间，格式为HH:mm:ss。
    - 维护时间窗开始和结束时间必须为指定的时间段，可参考[查询维护时间窗时间段](https://support.huaweicloud.com/api-dcs/ListMaintenanceWindows.html)获取。
    - 结束时间在开始时间基础上加四个小时，即当开始时间为22:00:00时，结束时间为02:00:00。
    - 该参数不能单独为空，若该值为空，则开始时间也为空，系统分配一个默认结束时间06:00:00。
  --no_password_access
    optional    boolean    body    是否允许免密码访问缓存实例。
    - true：该实例无需密码即可访问。
    - false：该实例必须通过密码认证才能访问。
    若未配置该参数则默认值为“false”。
  --password
    optional    string    body    缓存实例的认证信息
    > 当“no_password_access”配置为“false”或未配置时，请求消息中须包含password参数。
    Redis类型的缓存实例密码复杂度要求：
    - 输入长度为8到32位的字符串。
    - 新密码不能与旧密码相同。
    - 必须包含如下四种字符中的三种组合：
      - 小写字母
      - 大写字母
      - 数字
      - 特殊字符包括（`~!@#$^&*()-_=+\|{}:'",<.>/?）
  --port
    optional    integer    body    实例自定义端口。只有创建Redis4.0和Redis5.0实例才支持自定义端口，Redis3.0和Memcached实例不支持。
    
    创建Redis4.0和Redis5.0实例，如果没发送该参数或该参数为空，表示实例使用默认端口6379。如果自定义端口，端口范围为1~65535的任意数字。
  --private_ip
    optional    string    body    创建缓存实例手动指定的IP地址,支持Redis和Memcached。
  --publicip_id
    optional    string    body    Redis缓存实例绑定的弹性IP地址的id。
    
    如果开启了公网访问功能（即enable_publicip为true），该字段为必选。
  --rename_commands
    optional    object    body    支持自定义重命名高危命令。只有创建Redis4.0和Redis5.0实例才支持重命名高危命令，Redis3.0和Memcached实例不支持。
    
    创建Redis4.0和Redis5.0实例，如果没发送该参数或该参数为空，表示没有需要重命名的命令。当前支持重命名的高危命令有command、keys、flushdb、flushall和hgetall，其他命令暂不支持重命名。
  --security_group_id
    optional    string    body    指定实例所属的安全组。
    
    当engine为Redis且engine_version为3.0时，或engine为Memcached时，该参数为必选。Redis3.0和Memcached实例支持安全组访问控制。
    
    当engine为Redis且engine_version为4.0和5.0时，该参数为可选。Redis4.0和Redis5.0版本实例不支持安全组控制访问，只支持白名单控制。
    
    获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，在安全组的详情页面查找安全组ID。
    - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考[查询安全组列表](https://support.huaweicloud.com/api-vpc/vpc_sg01_0002.html)。
  --spec_param.cache_mode
    optional    string    body    副本数 **参数解释**： 实例类型。 **约束限制**： 不涉及。 **取值范围**： 1.ha：主备类型 2.single：单机类型 3.ha_rw_split：读写分离类型 4.proxy：proxy集群类型 5.cluster：cluster集群类型 **默认取值**： 不涉及。
  --spec_param.replica_count
    optional    integer    body    副本数 **参数解释**： 实例副本数。 **约束限制**： 不涉及。 **取值范围**： 1-10。 **默认取值**： 不涉及。
  --spec_param.sharding_count
    optional    integer    body    **参数解释**：
    实例分片数。
    **约束限制**：
    不涉及。
    **取值范围**：
    1-128。
    **默认取值**：
    不涉及。
  --tags.[N].key
    optional    string    body    标签键
    - 不能为空。
    - 对于同一资源键值唯一。
    - 长度不超过36个字符。
    - 标签的键必须唯一且输入不能为空。
  --tags.[N].value
    optional    string    body    标签值
    - action为create时必选。action为delete时非必选。
    - 长度不超过43个字符。
  --template_id
    optional    string    body    参数模板ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DCS CreateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS CreateInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "access_user": "",
    "az_codes": [
      {}
    ],
    "bss_param": {
      "charging_mode": "prePaid",
      "is_auto_pay": true,
      "is_auto_renew": false,
      "period_num": 1,
      "period_type": "month"
    },
    "capacity": 2,
    "description": "Test",
    "enable_publicip": false,
    "enable_ssl": false,
    "engine": "Redis",
    "engine_version": "3.0",
    "enterprise_project_id": "dcs-APITest",
    "enterprise_project_name": "dcs-APITest",
    "instance_backup_policy": {
      "backup_type": "auto",
      "periodical_backup_plan": {
        "backup_at": [
          {}
        ],
        "begin_at": "16:00-17:00",
        "period_type": "weekly",
        "timezone_offset": "+0800"
      },
      "save_days": 1
    },
    "instance_num": 1,
    "maintain_begin": "02:00:00",
    "maintain_end": "06:00:00",
    "name": "dcs-APITest",
    "no_password_access": false,
    "password": "********",
    "port": 6379,
    "private_ip": "192.168.0.133",
    "publicip_id": "",
    "rename_commands": {},
    "security_group_id": "4b95a790-5cfc-463d-8de5-42199e55371c",
    "spec_code": "redis.single.au1.large.1",
    "spec_param": {
      "cache_mode": "string",
      "replica_count": 0,
      "sharding_count": 0
    },
    "subnet_id": "a3bd29e4-d5bc-414c-a79a-1f35ee4ead88",
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ],
    "template_id": "b3ecc9c7-1133-4c47-a06a-21366e227d61",
    "vpc_id": "0402ea19-5457-4032-9d1b-eb48b98f6c66"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DCS CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单ID，仅在创建包周期实例时返回。
  instances.[N].instance_id
    string    缓存实例ID。
  instances.[N].instance_name
    string    缓存实例名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "instance_id": "3c49fd6b-fc7c-419e-9644-b6cce008653f",
      "instance_name": "dcs-test005"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
