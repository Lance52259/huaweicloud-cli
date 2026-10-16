# ListResourceInstances

查询凭据实例。通过标签过滤，筛选用户凭据，返回凭据列表。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/csms/{{resource_instances}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_instances
    required    string    path    定值为resource_instances。
  --action
    required    string    body    操作标识（可设置为“filter”或者“count”）。
     - filter：表示过滤。
     - count：表示查询总条数。
  --limit
    optional    string    body    查询记录数（“action”为“count”时，无需设置此参数），如果“action”为“filter”，默认为“10”。
    limit的取值范围为“1-1000”。
  --matches.[N].key
    optional    string    body    为要匹配的字段。
    约束：值只能为resource_name。
  --matches.[N].value
    optional    string    body    模糊匹配的值。
    
    约束：最大长度为255个字符，为空返回空值。
  --offset
    optional    string    body    索引位置。从offset指定的下一条数据开始查询。查询第一页数据时，将查询前一页数据时响应体中的值带入此参数（“action”为“count”时，无需设置此参数）。如果“action”为“filter”，offset默认为“0”。
    offset必须为数字，不能为负数。
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff
  --tags.[N].key
    optional    string    body    标签键。
  --tags.[N].values.[N]
    optional    array<string>    body    标签值集合。
    
    约束：最多包含10个value。标签列表中的标签value值不允许重复。标签列表如果为空列表，表示匹配任意值。标签列表中多个value之间是“或”的关系，在key已经满足要求的前提下，满足请求中的某个value就会匹配出来。
```

## 请求示例

1. 执行 `hcloud CSMS ListResourceInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSMS ListResourceInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "limit": "value",
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "offset": "value",
    "sequence": "value",
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_instances": "value"
  }
}
```

```bash
hcloud CSMS ListResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源ID。
  resources.[N].resource_detail.id
    string    凭据的资源标识符。
  resources.[N].resource_detail.name
    string    凭据名称。
  resources.[N].resource_detail.state
    string    凭据状态，取值如下：
    
    ENABLED：表示启用状态
    
    DISABLED：表示禁用状态
    
    PENDING_DELETE：表示待删除状态
    
    FROZEN：表示冻结状态
  resources.[N].resource_detail.kms_key_id
    string    用于加密凭据值的KMS主密钥的ID值。
  resources.[N].resource_detail.description
    string    凭据的描述信息。
  resources.[N].resource_detail.create_time
    integer    凭据创建时间，时间戳，即从1970年1月1日至该时间的总秒数。
  resources.[N].resource_detail.update_time
    integer    凭据上次更新时间，时间戳，即从1970年1月1日至该时间的总秒数。
  resources.[N].resource_detail.scheduled_delete_time
    integer    凭据计划删除时间，时间戳，即从1970年1月1日至该时间的总秒数。
    
    凭据不在删除计划中时，本项值为null。
  resources.[N].resource_detail.secret_type
    string    凭据类型
    
    - COMMON：通用凭据(默认)。用于应用系统中的各种敏感信息储存。
    - RDS：RDS凭据 。专门针对RDS的凭据，用于存储RDS的账号信息。（已不支持，使用RDS-FG替代）
    - RDS-FG：RDS凭据 。专门针对RDS的凭据，用于存储RDS的账号信息。
    - GaussDB-FG：TaurusDB凭据。专门针对TaurusDB的凭据，用于存储TaurusDB的账号信息。
  resources.[N].resource_detail.auto_rotation
    boolean    自动轮转
    
    取值：true 开启, false 关闭(默认)
  resources.[N].resource_detail.rotation_period
    string    轮转周期
    
    约束：6小时-8,760小时 （365天）
    
    类型：Integer[unit] ，Integer表示时间长度 。unit表示时间单位，d（天）、h（小时）、m（分钟）、s（秒）。例如 1d 表示一天，24h也表示一天
    
    说明：当开启自动轮转时，必须填写该值
  resources.[N].resource_detail.rotation_config
    string    轮转配置
    
    约束：范围不超过1024个字符。
    
    当secret_type为RDS-FG、GaussDB-FG时，配置为{"InstanceId":"","SecretSubType":""}
    
    说明：当secret_type为RDS-FG、GaussDB-FG时，必须填写该值
    
    InstanceId为实例ID,SecretSubType为轮转子类型，取值为：SingleUser，MultiUser。
    
    SingleUser：指定轮转类型为单用户模式轮转，每次轮转将指定账号重置为新的口令。
    
    MultiUser：指定轮转类型为双用户模式轮转，SYSCURRENT和SYSPREVIOUS分别引用其中一个账号。凭据轮转时，SYSPREVIOUS引用的账号口令会被重置为新的随机口令，随后凭据交换SYSCURRENT和SYSPREVIOUS对账号的引用。
  resources.[N].resource_detail.rotation_time
    integer    轮转时间戳
  resources.[N].resource_detail.next_rotation_time
    integer    下一次轮转时间戳
  resources.[N].resource_detail.event_subscriptions.[N]
    array<string>    基础事件类型。
  resources.[N].resource_detail.enterprise_project_id
    string    企业项目ID
  resources.[N].resource_detail.rotation_func_urn
    string    FunctionGraph函数的urn。
  resources.[N].resource_name
    string    资源名称，默认为空字符串。
  resources.[N].tags.[N].key
    string    标签的名称。
    同一个凭据，一个标签键只能对应一个标签值；不同的凭据可以使用相同的标签键。
    用户最多可以给单个凭据添加20个标签。
    
    约束：取值范围为1到128个字符，满足正则匹配"^((?!\\s)(?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)(?<!\\s)$"
  resources.[N].tags.[N].value
    string    标签的值。
    
    约束：取值范围不超过255个字符，满足正则匹配"^([\\p{L}\\p{Z}\\p{N}_.:\\/=+\\-@]*)$"
  resources.[N].sys_tags.[N].key
    string    标签键。
  resources.[N].sys_tags.[N].value
    string    标签值。
  total_count
    integer    总记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_id": "2d1152f2-290d-4756-a1d2-e12c14992416"
    },
    {
      "resource_detail": {
        "create_time": 1581507580000,
        "description": "",
        "id": "2d1152f2-290d-4756-a1d2-e12c14992416",
        "kms_key_id": "1213d410-ass1-1254-1a2d-3cca2sa2w554",
        "name": "example_name",
        "scheduled_delete_time": 1581507580000,
        "state": "ENABLED",
        "update_time": 1581507580000
      }
    },
    {
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value2"
        }
      ]
    },
    {
      "sys_tags": null
    },
    {
      "resource_name": "example_name"
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 502）

```json
{
  "error": "string"
}
```
### 错误响应示例（HTTP 504）

```json
{
  "error": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
