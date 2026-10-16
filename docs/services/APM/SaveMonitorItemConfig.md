# SaveMonitorItemConfig

保存监控项。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/apm-service/monitor-item-mgr/save-monitor-item-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --env_id
    required    integer    body    环境id。
  --monitor_item_id
    required    integer    body    监控项id。
  --config_value_list.[N].config_name
    optional    string    body    配置项名称。
  --config_value_list.[N].config_value
    optional    string    body    配置项值。
  --config_value_list.[N].should_override
    optional    boolean    body    是否重写。
  --interval
    optional    integer    body    采集间隔。
```

## 请求示例

1. 执行 `hcloud APM SaveMonitorItemConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM SaveMonitorItemConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "config_value_list": [
      {
        "config_name": "value",
        "config_value": "value",
        "should_override": true
      }
    ],
    "env_id": 1,
    "interval": 1,
    "monitor_item_id": 1
  }
}
```

```bash
hcloud APM SaveMonitorItemConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flag
    string    保存监控项返回状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flag": "ok"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
