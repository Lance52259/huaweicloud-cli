# BatchImportSecrets

批量导入凭据。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/secrets/batch-import`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --secrets.[N].name
    required    string    body    待创建凭据的名称。
    
    约束：取值范围为1到64个字符，满足正则匹配“^[a-zA-Z0-9_-]{1,64}$”。
  --secrets.[N].auto_rotation
    optional    boolean    body    自动轮转
    
    取值：true 开启 ,false 关闭 (默认)
  --secrets.[N].description
    optional    string    body    凭据的描述信息。
    
    约束：2048字节。
  --secrets.[N].enterprise_project_id
    optional    string    body    该参数针对企业用户使用。如果您是企业用户，且已创建企业项目，则请从下拉列表中为密钥选择需要绑定的企业项目，默认项目为“default”。
    未开通企业管理的用户页面则没有“企业项目”参数项，无需进行配置。
  --secrets.[N].event_subscriptions.[N]
    optional    array<string>    body    基础事件类型。
  --secrets.[N].kms_key_id
    optional    string    body    用于加密保护凭据值的KMS主密钥ID，如果您未指定此参数，凭据管理服务将默认使用名为csms/default的默认主密钥，用于加密您账号在本项目中创建的凭据值。如果用户账号下不存在该名称的主密钥，则凭据管理服务自动为您创建该名称的密钥。
  --secrets.[N].rotation_config
    optional    string    body    轮转配置
    
    约束：范围不超过1024个字符。
    
    当secret_type为RDS-FG、GaussDB-FG时，必须填写本参数，参数格式为{"InstanceId":"","SecretSubType":""}
    
    参数说明：InstanceId为实例ID,SecretSubType为轮转子类型，取值为：SingleUser，MultiUser。
    
    SingleUser：指定轮转类型为单用户模式轮转，每次轮转将指定账号重置为新的口令。
    
    MultiUser：指定轮转类型为双用户模式轮转，SYSCURRENT和SYSPREVIOUS分别引用其中一个账号。凭据轮转时，SYSPREVIOUS引用的账号口令会被重置为新的随机口令，随后凭据交换SYSCURRENT和SYSPREVIOUS对账号的引用。
  --secrets.[N].rotation_func_urn
    optional    string    body    FunctionGraph函数的urn。
  --secrets.[N].rotation_period
    optional    string    body    轮转周期
    
    约束：6小时-8,760小时 （365天）
    
    类型：Integer[unit] ，Integer表示时间长度 。unit表示时间单位，d（天）、h（小时）、m（分钟）、s（秒）。例如 1d 表示一天，24h也表示一天
    
    说明：当开启自动轮转时，必须填写该值
  --secrets.[N].secret_binary
    optional    string    body    二进制类型凭据在base64编码后的明文，凭据管理服务将其加密后，存入凭据的初始版本中。
    
    类型：base64编码的二进制数据对象。
    
    约束：secret_binary和secret_string必须且只能设置一个，最大32K。
  --secrets.[N].secret_string
    optional    string    body    文本类型凭据的明文，凭据管理服务将其加密后，存入凭据的初始版本中。
    
    约束：secret_binary和secret_string必须且只能设置一个，最大32K。
  --secrets.[N].secret_type
    optional    string    body    凭据类型
    
     - COMMON：通用凭据(默认)。用于应用系统中的各种敏感信息储存。
     - RDS：RDS凭据 。专门针对RDS的凭据，用于存储RDS的账号信息。（已不支持，使用RDS-FG替代）
     - RDS-FG：RDS凭据 。专门针对RDS的凭据，用于存储RDS的账号信息。
     - GaussDB-FG：TaurusDB凭据。专门针对TaurusDB的凭据，用于存储TaurusDB的账号信息。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSMS BatchImportSecrets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSMS BatchImportSecrets --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "secrets": [
      {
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
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSMS BatchImportSecrets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_list.[N].name
    string    名称
  error_list.[N].error_msg
    string    失败原因
  total
    integer    总条数
  success
    integer    成功条数
  failed
    integer    失败条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_list": [
    {
      "error_msg": "string",
      "name": "string"
    }
  ],
  "failed": 0,
  "success": 0,
  "total": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
