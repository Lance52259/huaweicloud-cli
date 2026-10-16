# ListConfigurations

查询指定实例的配置参数信息。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud DCS ListConfigurations --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  config_time
    string    实例操作时间。格式为：2017-03-31T12:24:46.297Z
  instance_id
    string    实例ID。
  redis_config.[N].param_value
    string    配置参数值。
  redis_config.[N].value_type
    string    配置参数的值类型。
  redis_config.[N].value_range
    string    配置参数的取值范围。
  redis_config.[N].description
    string    配置项的描述。
  redis_config.[N].default_value
    string    配置参数的默认值。
  redis_config.[N].param_name
    string    配置参数名称。
  redis_config.[N].param_id
    string    配置参数ID。
  config_status
    string    实例修改状态
    - UPDATING
    - FAILURE
    - SUCCESS
  status
    string    实例运行状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config_status": "SUCCESS",
  "config_time": "2020-07-06T07:04:31.464Z",
  "instance_id": "50829e5a-a4fc-4c01-8651-80be8a491602",
  "redis_config": {
    "default_value": "0",
    "description": "Close the connection after a client is idle for N seconds (0 to disable)",
    "param_id": "1",
    "param_name": "timeout",
    "param_value": "101",
    "value_range": "0-7200",
    "value_type": "Interger"
  },
  "status": "RUNNING"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
