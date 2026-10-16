# ShowParameterGroupDetail

根据参数模板ID获取指定参数模板详情。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/configurations/{{config_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言,默认：en-us。
  --config_id
    required    string    path    参数模板ID
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ShowParameterGroupDetail --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    参数模板ID。
  name
    string    参数模板名称。
  description
    string    参数模板描述。
  engine_version
    string    引擎版本。 [数据库版本。支持V2.0-2.3版本，取值为“V2.0-2.3”]。
  instance_mode
    string    实例部署形态。independent：独立；ha：主备。
  created_at
    string    创建时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  updated_at
    string    修改时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  configuration_parameters.[N].name
    string    特定参数名称。
  configuration_parameters.[N].value
    string    特定参数值。
  configuration_parameters.[N].need_restart
    boolean    参数是否需要重启。
    - 取值为"true"，需要重启。
    - 取值为"false"，不需要重启。
  configuration_parameters.[N].readonly
    boolean    该参数是否只读(true：只读；false：可编辑)。
  configuration_parameters.[N].value_range
    string    参数取值范围。
  configuration_parameters.[N].data_type
    string    参数类型，取值为“string”、“integer”、“boolean”、“list”、"all"或“float”之一。
  configuration_parameters.[N].description
    string    参数描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configuration_parameters": [
    {
      "data_type": "integer",
      "description": "Determines whether to audit the CREATE, DROP, and ALTER operations on GaussDB Kernel database objects. GaussDB Kernel database objects include databases, users, schemas, and tables. You can change the parameter value to audit only the operations on required database objects. During a forcible primary/standby failover, set audit_system_object to the maximum value and audit all DDL objects. If the parameter value is incorrectly changed, DDL audit logs will be lost. Contact customer service personnel to change it.",
      "name": "audit_system_object",
      "need_restart": true,
      "readonly": true,
      "value": "12294",
      "value_range": "0-2097151"
    }
  ],
  "created_at": "2022-08-05T08:15:07+0800",
  "description": "测试勿删",
  "engine_version": "V2.0-2.3",
  "id": "3ca44134a16d4bbab8eb701e025b19f7pr14",
  "instance_mode": "independent",
  "name": "paramTemplate-a867",
  "updated_at": "2022-08-05T08:15:07+0800"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
