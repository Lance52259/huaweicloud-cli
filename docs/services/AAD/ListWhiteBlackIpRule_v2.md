# ListWhiteBlackIpRule

查询DDoS攻击防护的黑白名单列表

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/policies/ddos/blackwhite-list`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    query    instanceId
  --type
    required    string    query    white-白名单，black-黑名单
```

## 请求示例

```bash
hcloud AAD ListWhiteBlackIpRule/v2 --cli-profile=profileName --instance_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    total
  ips.[N].ip
    string    黑白名单ip
  ips.[N].desc
    string    描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ips": [
    {
      "desc": "string",
      "ip": "string"
    }
  ],
  "total": 4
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
