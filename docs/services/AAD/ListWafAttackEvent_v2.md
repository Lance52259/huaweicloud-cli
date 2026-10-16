# ListWafAttackEvent

查询攻击事件列表

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/domains/waf-info/attack/event`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domains
    optional    string    query    不传时代表全部域名
  --end_time
    optional    string    query    结束时间（毫秒时间戳）
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
  --overseas_type
    optional    integer    query    实例类型，0-大陆，1-海外
  --recent
    optional    string    query    枚举值：yesterday,today,3days,1week,1month
    与开始结束时间不同时为空
  --sip
    optional    string    query    攻击源IP
  --start_time
    optional    string    query    开始时间（毫秒时间戳）
```

## 请求示例

1. 执行 `hcloud AAD ListWafAttackEvent/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD ListWafAttackEvent/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "domains": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "overseas_type": 1,
    "recent": "value",
    "sip": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud AAD ListWafAttackEvent/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    total
  list.[N].id
    string    id
  list.[N].domain
    string    攻击目标域名
  list.[N].time
    integer    攻击时间
  list.[N].sip
    string    攻击源IP
  list.[N].action
    string    防御动作
  list.[N].url
    string    攻击url
  list.[N].type
    string    攻击类型
  list.[N].backend.protocol
    string    当前后端协议
  list.[N].backend.port
    integer    当前后端端口
  list.[N].backend.host
    string    当前后端 Host 值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "list": [
    {
      "action": "block",
      "backend": {
        "host": "1.1.1.1",
        "port": 443,
        "protocol": "HTTPS"
      },
      "domain": "www.yangqi-cc.com",
      "id": "20-4012b40c5dcd424c5488b53aa01ddfe1",
      "sip": "10.172.190.37",
      "time": 1726279906000,
      "type": "cc",
      "url": "/opt"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
