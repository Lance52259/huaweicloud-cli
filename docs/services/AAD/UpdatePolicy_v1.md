# UpdatePolicy

更新策略

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`PUT /v1/cnad/policies/{{policy_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --policy_id
    required    string    path    策略id
  --description
    optional    string    body    描述
  --icmp
    optional    string    body    icmp协议设置。block：封禁，unblock：不封禁，limiting：限速
  --icmp_traffic_limiting
    optional    integer    body    icmp自定义限速值，icmp取值limiting情况下，如果该值为空表示不限速
  --name
    optional    string    body    策略名
  --other
    optional    string    body    other协议设置。block：封禁，unblock：不封禁，limiting：限速
  --other_traffic_limiting
    optional    integer    body    other自定义限速值，other取值limiting情况下，如果该值为空表示不限速
  --tcp
    optional    string    body    tcp协议设置。block：封禁，unblock：不封禁，limiting：限速
  --tcp_fragment_rate_limiting
    optional    integer    body    tcp分片自定义限速值，tcp取值limiting情况下，如果该值为空表示不限速
  --tcp_traffic_limiting
    optional    integer    body    tcp自定义限速值，tcp取值limiting情况下，如果该值为空表示不限速
  --threshold
    optional    integer    body    清洗阈值
  --udp
    optional    string    body    udp协议设置。block：封禁，unblock：不封禁，limiting：限速
  --udp_fragment_rate_limiting
    optional    integer    body    udp分片自定义限速值，udp取值limiting情况下，如果该值为空表示不限速
  --udp_traffic_limiting
    optional    integer    body    udp自定义限速值，udp取值limiting情况下，如果该值为空表示不限速
```

## 请求示例

1. 执行 `hcloud AAD UpdatePolicy/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD UpdatePolicy/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "icmp": "value",
    "icmp_traffic_limiting": 1,
    "name": "value",
    "other": "value",
    "other_traffic_limiting": 1,
    "tcp": "value",
    "tcp_fragment_rate_limiting": 1,
    "tcp_traffic_limiting": 1,
    "threshold": 1,
    "udp": "value",
    "udp_fragment_rate_limiting": 1,
    "udp_traffic_limiting": 1
  },
  "path": {
    "policy_id": "value"
  }
}
```

```bash
hcloud AAD UpdatePolicy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
