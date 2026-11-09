# SaveMonitorItemConfig

保存监控项。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/apm-service/monitor-item-mgr/save-monitor-item-config`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud APM SaveMonitorItemConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM SaveMonitorItemConfig --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "config_value_list": [
      {
        "config_name": "string",
        "config_value": "string",
        "should_override": true
      }
    ],
    "env_id": 0,
    "interval": 0,
    "monitor_item_id": 0
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APM SaveMonitorItemConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
