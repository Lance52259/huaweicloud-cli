# QueryTuningParams

查询高级设置参数。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/job/{{job_id}}/tuning-params/query-params`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --job_id
    required    string    path    任务ID，如果是主备任务，使用父任务ID。
```

## 请求示例

```bash
hcloud DRS QueryTuningParams/v3 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  full_sync.[N].param_name
    string    参数名称。
  full_sync.[N].param_value
    string    参数取值。
  full_sync.[N].availability
    string    是否可用。
  full_sync.[N].range
    string    参数范围。
  incre_capture.[N].param_name
    string    参数名称。
  incre_capture.[N].param_value
    string    参数取值。
  incre_capture.[N].availability
    string    是否可用。
  incre_capture.[N].range
    string    参数范围。
  incre_apply.[N].param_name
    string    参数名称。
  incre_apply.[N].param_value
    string    参数取值。
  incre_apply.[N].availability
    string    是否可用。
  incre_apply.[N].range
    string    参数范围。
  incre_relay.[N].param_name
    string    参数名称。
  incre_relay.[N].param_value
    string    参数取值。
  incre_relay.[N].availability
    string    是否可用。
  incre_relay.[N].range
    string    参数范围。
  modify_result
    string    参数修改是否成功，查询参数时不返回该字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "incre_capture": [
    {
      "availability": "true",
      "param_name": "hisKmsInfo",
      "param_value": " "
    }
  ],
  "incre_relay": [
    {
      "availability": "true",
      "param_name": "fetchLogByTable",
      "param_value": "false",
      "range": "true,false"
    },
    {
      "availability": "true",
      "param_name": "excludeUsers",
      "param_value": " "
    },
    {
      "availability": "true",
      "param_name": "slotAdvanceInterval",
      "param_value": "1",
      "range": "[1,2147483647]"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
