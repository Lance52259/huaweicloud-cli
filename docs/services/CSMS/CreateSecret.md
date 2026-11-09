# CreateSecret

创建新的凭据，并将凭据值存入凭据的初始版本。

凭据管理服务将凭据值加密后，存储在凭据对象下的版本中。每个版本可与多个凭据版本状态相关联，凭据版本状态用于标识凭据版本处于的阶段，没有版本状态标记的版本视为已弃用，可用凭据管理服务自动删除。

初始版本的状态被标记为SYSCURRENT。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/secrets`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    待创建凭据的名称。
    
    约束：取值范围为1到64个字符，满足正则匹配“^[a-zA-Z0-9_-]{1,64}$”。
  --auto_rotation
    optional    boolean    body    自动轮转
    
    取值：true 开启 ,false 关闭 (默认)
  --description
    optional    string    body    凭据的描述信息。
    
    约束：2048字节。
  --enterprise_project_id
    optional    string    body    该参数针对企业用户使用。如果您是企业用户，且已创建企业项目，则请从下拉列表中为密钥选择需要绑定的企业项目，默认项目为“default”。
    未开通企业管理的用户页面则没有“企业项目”参数项，无需进行配置。
  --event_subscriptions.[N]
    optional    array<string>    body    基础事件类型。
  --kms_key_id
    optional    string    body    用于加密保护凭据值的KMS主密钥ID，如果您未指定此参数，凭据管理服务将默认使用名为csms/default的默认主密钥，用于加密您账号在本项目中创建的凭据值。如果用户账号下不存在该名称的主密钥，则凭据管理服务自动为您创建该名称的密钥。
  --rotation_config
    optional    string    body    轮转配置
    
    约束：范围不超过1024个字符。
    
    当secret_type为RDS-FG、GaussDB-FG时，必须填写本参数，参数格式为{"InstanceId":"","SecretSubType":""}
    
    参数说明：InstanceId为实例ID,SecretSubType为轮转子类型，取值为：SingleUser，MultiUser。
    
    SingleUser：指定轮转类型为单用户模式轮转，每次轮转将指定账号重置为新的口令。
    
    MultiUser：指定轮转类型为双用户模式轮转，SYSCURRENT和SYSPREVIOUS分别引用其中一个账号。凭据轮转时，SYSPREVIOUS引用的账号口令会被重置为新的随机口令，随后凭据交换SYSCURRENT和SYSPREVIOUS对账号的引用。
  --rotation_func_urn
    optional    string    body    FunctionGraph函数的urn。
  --rotation_period
    optional    string    body    轮转周期
    
    约束：6小时-8,760小时 （365天）
    
    类型：Integer[unit] ，Integer表示时间长度 。unit表示时间单位，d（天）、h（小时）、m（分钟）、s（秒）。例如 1d 表示一天，24h也表示一天
    
    说明：当开启自动轮转时，必须填写该值
  --secret_binary
    optional    string    body    二进制类型凭据在base64编码后的明文，凭据管理服务将其加密后，存入凭据的初始版本中。
    
    类型：base64编码的二进制数据对象。
    
    约束：secret_binary和secret_string必须且只能设置一个，最大32K。
  --secret_string
    optional    string    body    文本类型凭据的明文，凭据管理服务将其加密后，存入凭据的初始版本中。
    
    约束：secret_binary和secret_string必须且只能设置一个，最大32K。
  --secret_type
    optional    string    body    凭据类型
    
     - COMMON：通用凭据(默认)。用于应用系统中的各种敏感信息储存。
     - RDS：RDS凭据 。专门针对RDS的凭据，用于存储RDS的账号信息。（已不支持，使用RDS-FG替代）
     - RDS-FG：RDS凭据 。专门针对RDS的凭据，用于存储RDS的账号信息。
     - GaussDB-FG：TaurusDB凭据。专门针对TaurusDB的凭据，用于存储TaurusDB的账号信息。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSMS CreateSecret --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSMS CreateSecret --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auto_rotation": "this is a demo secret auto rotation",
    "description": "this is a demo",
    "enterprise_project_id": "xxxxxxxx-6545-44be-988f-6880a2cb0e2f",
    "event_subscriptions": [
      {}
    ],
    "kms_key_id": "0d0466b0-e727-4d9c-b35d-f84bb474a37f",
    "name": "demo",
    "rotation_config": "this is a demo secret rotation config",
    "rotation_func_urn": "urn:fss:{region}:46b6f338fc3445b8846c71dfb1fbxxxx:function:default:test2-0:latest",
    "rotation_period": "this is a demo secret rotation period",
    "secret_binary": "this is a demo secret binary",
    "secret_string": "this is a demo secret string",
    "secret_type": "COMMON"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSMS CreateSecret --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  secret.id
    string    凭据的资源标识符。
  secret.name
    string    凭据名称。
  secret.state
    string    凭据状态，取值如下：
    
    ENABLED：表示启用状态
    
    DISABLED：表示禁用状态
    
    PENDING_DELETE：表示待删除状态
    
    FROZEN：表示冻结状态
  secret.kms_key_id
    string    用于加密凭据值的KMS主密钥的ID值。
  secret.description
    string    凭据的描述信息。
  secret.create_time
    integer    凭据创建时间，时间戳，即从1970年1月1日至该时间的总秒数。
  secret.update_time
    integer    凭据上次更新时间，时间戳，即从1970年1月1日至该时间的总秒数。
  secret.scheduled_delete_time
    integer    凭据计划删除时间，时间戳，即从1970年1月1日至该时间的总秒数。
    
    凭据不在删除计划中时，本项值为null。
  secret.secret_type
    string    凭据类型
    
    - COMMON：通用凭据(默认)。用于应用系统中的各种敏感信息储存。
    - RDS：RDS凭据 。专门针对RDS的凭据，用于存储RDS的账号信息。（已不支持，使用RDS-FG替代）
    - RDS-FG：RDS凭据 。专门针对RDS的凭据，用于存储RDS的账号信息。
    - GaussDB-FG：TaurusDB凭据。专门针对TaurusDB的凭据，用于存储TaurusDB的账号信息。
  secret.auto_rotation
    boolean    自动轮转
    
    取值：true 开启, false 关闭(默认)
  secret.rotation_period
    string    轮转周期
    
    约束：6小时-8,760小时 （365天）
    
    类型：Integer[unit] ，Integer表示时间长度 。unit表示时间单位，d（天）、h（小时）、m（分钟）、s（秒）。例如 1d 表示一天，24h也表示一天
    
    说明：当开启自动轮转时，必须填写该值
  secret.rotation_config
    string    轮转配置
    
    约束：范围不超过1024个字符。
    
    当secret_type为RDS-FG、GaussDB-FG时，配置为{"InstanceId":"","SecretSubType":""}
    
    说明：当secret_type为RDS-FG、GaussDB-FG时，必须填写该值
    
    InstanceId为实例ID,SecretSubType为轮转子类型，取值为：SingleUser，MultiUser。
    
    SingleUser：指定轮转类型为单用户模式轮转，每次轮转将指定账号重置为新的口令。
    
    MultiUser：指定轮转类型为双用户模式轮转，SYSCURRENT和SYSPREVIOUS分别引用其中一个账号。凭据轮转时，SYSPREVIOUS引用的账号口令会被重置为新的随机口令，随后凭据交换SYSCURRENT和SYSPREVIOUS对账号的引用。
  secret.rotation_time
    integer    轮转时间戳
  secret.next_rotation_time
    integer    下一次轮转时间戳
  secret.event_subscriptions.[N]
    array<string>    基础事件类型。
  secret.enterprise_project_id
    string    企业项目ID
  secret.rotation_func_urn
    string    FunctionGraph函数的urn。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "secret": {
    "auto_rotation": true,
    "create_time": 1581507580000,
    "description": "description",
    "event_subscriptions": [
      "pocEvent"
    ],
    "id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
    "kms_key_id": "b168fe00ff56492495a7d22974df2d0b",
    "name": "test",
    "next_rotation_time": 1668629140000,
    "rotation_config": "{'InstanceId':'63616bceef2c45409575d762a498318bin01','SecretSubType':'MultiUser'}",
    "rotation_func_urn": "urn:fss:{region}:46b6f338fc3445b8846c71dfb1fbxxxx:function:default:test2-0:latest",
    "rotation_period": "1d",
    "rotation_time": 1668567940000,
    "scheduled_delete_time": 1581507580000,
    "secret_type": "RDS-FG",
    "state": "ENABLED",
    "update_time": 1581507580000
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
