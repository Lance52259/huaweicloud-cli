# ListDDoSFlow

查询DDoS攻击防护BPS/PPS流量

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/instances/{{instance_id}}/ddos-info/flow`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    path    实例ID
  --end_time
    required    string    query    结束时间（毫秒时间戳）
  --ip
    required    string    query    高防IP
  --start_time
    required    string    query    开始时间（毫秒时间戳）
  --type
    required    string    query    请求类型 pps、bps
```

## 请求示例

1. 执行 `hcloud AAD ListDDoSFlow/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD ListDDoSFlow/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value"
  },
  "query": {
    "end_time": "value",
    "ip": "value",
    "start_time": "value",
    "type": "value"
  }
}
```

```bash
hcloud AAD ListDDoSFlow/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flow_bps.[N].utime
    integer    数据时间
  flow_bps.[N].attack_bps
    integer    攻击流量
  flow_bps.[N].normal_bps
    integer    正常流量
  flow_pps.[N].utime
    integer    数据时间
  flow_pps.[N].attack_pps
    integer    攻击包速率
  flow_pps.[N].normal_pps
    integer    正常包速率
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flow_bps": [
    {
      "attack_bps": 15,
      "normal_bps": 53,
      "utime": 26
    }
  ],
  "flow_pps": [
    {
      "attack_pps": 47,
      "normal_pps": 51,
      "utime": 11
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_description": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
