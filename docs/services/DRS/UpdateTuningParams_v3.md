# UpdateTuningParams

修改调优参数的值。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/job/{{job_id}}/tuning-params/modify-params`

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
    required    string    path    租户在某一Region下的Job ID，如果是主备任务，使用父任务ID。
  --full_sync.{*}
    optional    string    body    全量参数的参数名及对应的取值
  --incre_apply.{*}
    optional    string    body    增量回放参数的参数名及对应的取值
  --incre_capture.{*}
    optional    string    body    增量抓取参数的参数名及对应的取值
  --incre_relay.{*}
    optional    string    body    增量日志拉取参数的参数名及对应的取值
    -slotAdvanceInterval： 源库逻辑复制槽推进间隔
  --recovery
    optional    boolean    body    初始化参数，首次调用时需要传true，其他时候不传。
```

## 请求示例

1. 执行 `hcloud DRS UpdateTuningParams/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS UpdateTuningParams/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "full_sync": {
      "{*}": "value"
    },
    "incre_apply": {
      "{*}": "value"
    },
    "incre_capture": {
      "{*}": "value"
    },
    "incre_relay": {
      "{*}": "value"
    },
    "recovery": true
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRS UpdateTuningParams/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  "full_sync": [],
  "incre_apply": [],
  "incre_capture": [],
  "incre_relay": [
    {
      "param_name": "slotAdvanceInterval",
      "param_value": "5"
    }
  ],
  "modify_result": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
