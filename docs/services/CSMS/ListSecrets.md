# ListSecrets

查询当前用户在本项目下创建的所有凭据。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/secrets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --event_name
    optional    string    query    指定事件名称时，仅返回关联该事件的凭据
  --limit
    optional    string    query    每页返回的个数。
    
    默认值：50。
  --marker
    optional    string    query    分页查询起始的凭据名称，为空时为查询第一页
```

## 请求示例

```bash
hcloud CSMS ListSecrets --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  secrets.[N].id
    string    凭据的资源标识符。
  secrets.[N].name
    string    凭据名称。
  secrets.[N].state
    string    凭据状态，取值如下：
    
    ENABLED：表示启用状态
    
    DISABLED：表示禁用状态
    
    PENDING_DELETE：表示待删除状态
    
    FROZEN：表示冻结状态
  secrets.[N].kms_key_id
    string    用于加密凭据值的KMS主密钥的ID值。
  secrets.[N].description
    string    凭据的描述信息。
  secrets.[N].create_time
    integer    凭据创建时间，时间戳，即从1970年1月1日至该时间的总秒数。
  secrets.[N].update_time
    integer    凭据上次更新时间，时间戳，即从1970年1月1日至该时间的总秒数。
  secrets.[N].scheduled_delete_time
    integer    凭据计划删除时间，时间戳，即从1970年1月1日至该时间的总秒数。
    
    凭据不在删除计划中时，本项值为null。
  secrets.[N].secret_type
    string    凭据类型
    
    - COMMON：通用凭据(默认)。用于应用系统中的各种敏感信息储存。
    - RDS：RDS凭据 。专门针对RDS的凭据，用于存储RDS的账号信息。（已不支持，使用RDS-FG替代）
    - RDS-FG：RDS凭据 。专门针对RDS的凭据，用于存储RDS的账号信息。
    - GaussDB-FG：TaurusDB凭据。专门针对TaurusDB的凭据，用于存储TaurusDB的账号信息。
  secrets.[N].auto_rotation
    boolean    自动轮转
    
    取值：true 开启, false 关闭(默认)
  secrets.[N].rotation_period
    string    轮转周期
    
    约束：6小时-8,760小时 （365天）
    
    类型：Integer[unit] ，Integer表示时间长度 。unit表示时间单位，d（天）、h（小时）、m（分钟）、s（秒）。例如 1d 表示一天，24h也表示一天
    
    说明：当开启自动轮转时，必须填写该值
  secrets.[N].rotation_config
    string    轮转配置
    
    约束：范围不超过1024个字符。
    
    当secret_type为RDS-FG、GaussDB-FG时，配置为{"InstanceId":"","SecretSubType":""}
    
    说明：当secret_type为RDS-FG、GaussDB-FG时，必须填写该值
    
    InstanceId为实例ID,SecretSubType为轮转子类型，取值为：SingleUser，MultiUser。
    
    SingleUser：指定轮转类型为单用户模式轮转，每次轮转将指定账号重置为新的口令。
    
    MultiUser：指定轮转类型为双用户模式轮转，SYSCURRENT和SYSPREVIOUS分别引用其中一个账号。凭据轮转时，SYSPREVIOUS引用的账号口令会被重置为新的随机口令，随后凭据交换SYSCURRENT和SYSPREVIOUS对账号的引用。
  secrets.[N].rotation_time
    integer    轮转时间戳
  secrets.[N].next_rotation_time
    integer    下一次轮转时间戳
  secrets.[N].event_subscriptions.[N]
    array<string>    基础事件类型。
  secrets.[N].enterprise_project_id
    string    企业项目ID
  secrets.[N].rotation_func_urn
    string    FunctionGraph函数的urn。
  page_info.next_marker
    string    下一页查询地址（本页的末尾凭据名称，下一页起始凭据名称）。
  page_info.previous_marker
    string    本页的起始凭据名称，上一页末尾凭据名称。
  page_info.current_count
    integer    本页返回条目数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "secret-name-test",
    "previous_marker": "secret-name-test"
  },
  "secrets": [
    {
      "auto_rotation": true,
      "create_time": 1581507580000,
      "description": "description",
      "event_subscriptions": [
        "pocEvent"
      ],
      "id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
      "kms_key_id": "b168fe00ff56492495a7d22974df2d0b",
      "name": "secret-name-test",
      "next_rotation_time": 1668629140000,
      "rotation_config": "{'InstanceId':'indstance id','SecretSubType':'MultiUser'}",
      "rotation_period": "1d",
      "rotation_time": 1668567940000,
      "scheduled_delete_time": 1581507580000,
      "secret_type": "RDS-FG",
      "state": "ENABLED",
      "update_time": 1581507580000
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
