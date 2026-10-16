# ModifyParameterConfigTemplate

根据参数模板ID修改参数模板。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/configurations/{{config_id}}`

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
  --values.{*}
    required    string    body    参数值对象Map<String,String>，用户基于默认参数模板自定义的参数值。
  --description
    optional    string    body    参数组模板描述。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ModifyParameterConfigTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ModifyParameterConfigTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "values": {
      "{*}": "value"
    }
  },
  "path": {
    "config_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ModifyParameterConfigTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务id。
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
  "engine_version": "2.3",
  "id": "3ca44134a16d4bbab8eb701e025b19f7pr14",
  "instance_mode": "independent",
  "name": "paramTemplate-a867",
  "updated_at": "2022-08-05T08:15:07+0800"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
