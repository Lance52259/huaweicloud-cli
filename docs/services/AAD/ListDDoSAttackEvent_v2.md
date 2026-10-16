# ListDDoSAttackEvent

查询DDoS攻击事件列表

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`POST /v2/aad/instances/{{instance_id}}/ddos-info/attack/events`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    path    实例id
  --end_time
    required    string    body    结束时间（毫秒时间戳）
  --ip
    required    string    body    高防ip
  --limit
    required    integer    body    限制条数，范围1-100
  --offset
    required    integer    body    偏移量
  --start_time
    required    string    body    开始时间（毫秒时间戳）
  --attack_flow_low
    optional    string    body    攻击流量最小值
  --attack_flow_up
    optional    string    body    攻击流量最大值
  --attack_status
    optional    string    body    攻击状态：attack-攻击; normal-结束攻击
```

## 请求示例

1. 执行 `hcloud AAD ListDDoSAttackEvent/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD ListDDoSAttackEvent/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "attack_flow_low": "value",
    "attack_flow_up": "value",
    "attack_status": "value",
    "end_time": "value",
    "ip": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  },
  "path": {
    "instance_id": "value"
  }
}
```

```bash
hcloud AAD ListDDoSAttackEvent/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    total
  data.[N].zone_ip
    string    防护IP
  data.[N].start_time
    string    开始时间（毫秒时间戳）
  data.[N].end_time
    string    结束时间（毫秒时间戳）
  data.[N].max_drop_kbps
    string    攻击流量峰值，单位“kbps”
  data.[N].max_drop_pps
    string    攻击报文数峰值，单位“pps”
  data.[N].max_in_kbps
    string    入流量峰值，单位“kbps”
  data.[N].max_in_pps
    string    入报文数峰值，单位“pps”
  data.[N].attack_types
    string    攻击类型
  data.[N].attack_ips
    string    攻击源IP
  data.[N].attack_ips_desc
    string    攻击IP描述
  data.[N].attack_status
    string    攻击状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "attackIps": "",
      "attackIpsDesc": "",
      "attackStatus": "NORMAL",
      "attackTypes": "Location Attack",
      "endTime": "1719194207000",
      "maxDropKbps": "417",
      "maxDropPps": "594",
      "maxInKbps": "426",
      "maxInPps": "606",
      "startTime": "1719193603000",
      "zoneIP": "10.10.10.10"
    }
  ],
  "total": 1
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
