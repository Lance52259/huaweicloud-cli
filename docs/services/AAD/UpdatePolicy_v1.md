# UpdatePolicy

更新策略

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`PUT /v1/cnad/policies/{{policy_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud AAD UpdatePolicy/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD UpdatePolicy/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "描述",
    "icmp": "block",
    "icmp_traffic_limiting": 100,
    "name": "name",
    "other": "block",
    "other_traffic_limiting": 100,
    "tcp": "bloc",
    "tcp_fragment_rate_limiting": 100,
    "tcp_traffic_limiting": 100,
    "threshold": 100,
    "udp": "block",
    "udp_fragment_rate_limiting": 100,
    "udp_traffic_limiting": 100
  },
  "path": {
    "policy_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AAD UpdatePolicy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
