# ListInstances

查询租户的缓存实例列表，支持按照条件查询。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --include_delete
    optional    string    query    是否返回已删除的实例数。
    当参数值为“true”时，返回已删除的实例数。参数值为“false”或者其他值，不返回已删除的实例数。
  --include_failure
    optional    string    query    是否返回创建失败的实例数。
    当参数值为“true”时，返回创建失败的实例数。参数值为“false”或者其他值，不返回创建失败的实例数。
  --instance_id
    optional    string    query    实例ID。
  --ip
    optional    string    query    连接缓存实例的IP地址。
  --limit
    optional    integer    query    每页显示条数，最小值为1，最大值为1000，若不设置该参数，则为10。
  --name
    optional    string    query    实例名称。
  --name_equal
    optional    string    query    是否按照实例名称进行精确匹配查询。
    
    和name字段对应，name字段为模糊匹配的用例名，name_equal是精确匹配的用例名。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
  --status
    optional    string    query    实例状态。详细状态说明见[缓存实例状态说明](https://support.huaweicloud.com/api-dcs/dcs-api-0312047.html)
  --tags
    optional    string    query    根据实例标签键值对进行查询。{key}表示标签键，{value}表示标签值。
    
    如果同时使用多个标签键值对进行查询，中间使用逗号分隔开，表示查询同时包含指定标签键值对的实例。
```

## 请求示例

1. 执行 `hcloud DCS ListInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS ListInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "include_delete": "value",
    "include_failure": "value",
    "instance_id": "value",
    "ip": "value",
    "limit": 1,
    "name": "value",
    "name_equal": "value",
    "offset": 1,
    "status": "value",
    "tags": "value"
  }
}
```

```bash
hcloud DCS ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_num
    integer    实例个数。
  instances.[N].publicip_id
    string    Redis缓存实例绑定的弹性IP地址的id。
    如果未开启公网访问功能，该字段值为null。
  instances.[N].vpc_name
    string    VPC的名称。
  instances.[N].charging_mode
    integer    计费模式，0表示按需计费，1表示包年/包月计费。
  instances.[N].vpc_id
    string    VPC ID。
  instances.[N].subnet_id
    string    子网ID。
  instances.[N].security_group_id
    string    安全组ID。
  instances.[N].created_at
    string    创建时间。格式为：2017-03-31T12:24:46.297Z
  instances.[N].updated_at
    string    更新时间。格式为：2017-03-31T19:24:46.297Z
  instances.[N].enable_ssl
    boolean    Redis缓存实例开启公网访问功能时，是否选择支持ssl。
    - true：开启
    - false：不开启
  instances.[N].max_memory
    integer    总内存，单位：MB。
  instances.[N].used_memory
    integer    已使用的内存，单位：MB。
  instances.[N].publicip_address
    string    Redis缓存实例绑定的弹性IP地址。
    如果未开启公网访问功能，该字段值为null。
  instances.[N].capacity
    integer    缓存容量（G Byte）。
  instances.[N].capacity_minor
    string    小规格缓存容量（G Byte）。
  instances.[N].order_id
    string    订单ID，仅在创建包周期实例时返回。按需实例时此值为null
  instances.[N].maintain_begin
    string    维护时间窗开始时间，为UTC时间，格式为HH:mm:ss。
  instances.[N].maintain_end
    string    维护时间窗结束时间，为UTC时间，格式为HH:mm:ss。
  instances.[N].engine
    string    缓存引擎。
  instances.[N].engine_version
    string    缓存版本。
  instances.[N].service_upgrade
    boolean    实例是否存在升级任务。
    - true：存在
    - false：不存在
  instances.[N].no_password_access
    string    是否允许免密码访问缓存实例。
    - true：该实例无需密码即可访问。
    - false：该实例必须通过密码认证才能访问。
  instances.[N].service_task_id
    string    升级任务的ID。
    - 当service_upgrade为true时，为升级任务的ID。
    - 当service_upgrade为false时，该参数为空。
  instances.[N].ip
    string    连接缓存实例的IP地址。如果是集群实例，返回多个IP地址，使用逗号分隔。如：192.168.0.1，192.168.0.2。
  instances.[N].access_user
    string    通过密码认证访问缓存实例的认证用户名。
  instances.[N].instance_id
    string    实例ID。
  instances.[N].enable_publicip
    boolean    Redis缓存实例是否开启公网访问功能。
    - true：开启
    - false：不开启
  instances.[N].port
    integer    缓存的端口。
  instances.[N].user_id
    string    用户id。
  instances.[N].user_name
    string    用户名。
  instances.[N].domain_name
    string    实例的域名。
  instances.[N].readonly_domain_name
    string    实例的只读域名，只有主备实例有该字段。
  instances.[N].name
    string    实例名称。
  instances.[N].spec_code
    string    产品规格编码。
  instances.[N].status
    string    实例状态。详细状态说明见[缓存实例状态说明](https://support.huaweicloud.com/api-dcs/dcs-api-0312047.html)。
  instances.[N].tags.[N].key
    string    标签键
    - 不能为空。
    - 对于同一资源键值唯一。
    - 长度不超过36个字符。
    - 标签的键必须唯一且输入不能为空。
  instances.[N].tags.[N].value
    string    标签值
    - action为create时必选。action为delete时非必选。
    - 长度不超过43个字符。
  instances.[N].enterprise_project_id
    string    企业项目ID。
  instances.[N].description
    string    实例描述备注
  instances.[N].cpu_type
    string    实例CPU类型，通常为x86_64或aarch64
  instances.[N].az_codes.[N]
    array<string>    有资源的可用区编码。
  instances.[N].features.support_acl
    boolean    是否支持acl
    - true：是
    - false：否
  instances.[N].features.support_transparent_client_ip
    boolean    实例是否支持客户端ip透传
    - true：是
    - false：否
  instances.[N].features.support_ssl
    boolean    是否支持SSL
    - true：是
    - false：否
  instances.[N].features.support_audit_log
    boolean    是否支持审计日志
    - true: 是
    - false: 否
  instances.[N].sub_status
    string    实例子状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_num": 1,
  "instances": [
    {
      "access_user": null,
      "az_codes": [
        {
          "az_code": "cn-north-4a"
        }
      ],
      "capacity": 4,
      "capacity_minor": null,
      "charging_mode": 0,
      "cpu_type": "x86_64",
      "created_at": "2019-05-31T03:15:40.631Z",
      "description": "实例描述备注",
      "domain_name": null,
      "enable_publicip": false,
      "enable_ssl": false,
      "engine": "Redis",
      "engine_version": "3.0",
      "enterprise_project_id": 0,
      "instance_id": "12073516-dab2-40a8-a285-4c5da07891ae",
      "ip": "192.168.0.82",
      "maintain_begin": "02:00:00",
      "maintain_end": "06:00:00",
      "max_memory": 3277,
      "name": "dcs-single-test-1",
      "no_password_access": "false",
      "port": 6379,
      "publicip_address": null,
      "publicip_id": {},
      "security_group_id": "0cc8fdb7-872a-49da-a062-88ccc39463b5",
      "service_task_id": "",
      "service_upgrade": false,
      "spec_code": "dcs.single_node",
      "status": "RUNNING",
      "subnet_id": "b9848bd2-5557-4855-8fac-36fc6e43d16a",
      "tags": [
        {
          "key": 1,
          "value": "DCS"
        }
      ],
      "used_memory": 1,
      "user_id": "d53977d1adfb49c5b025ba7d33a13fd7",
      "user_name": "hwclouduser",
      "vpc_id": "f963ebe1-0346-4ab6-ad35-4d56154fb4ab",
      "vpc_name": "vpc-weihuazu"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4800",
  "error_msg": "Invalid offset in the request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
