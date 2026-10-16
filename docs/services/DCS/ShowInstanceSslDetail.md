# ShowInstanceSslDetail

查询实例SSL信息。该接口目前仅针对Redis 6.0[基础版](tag:hws,hws_hk)版本实例。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/ssl`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud DCS ShowInstanceSslDetail --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enabled
    boolean    开启或关闭SSL。true：开启/false：关闭
  ip
    string    SSL连接IP。
  port
    string    SSL连接端口。
  domain_name
    string    SSL连接域名。
  ssl_expired_at
    string    SSL证书有效期（UTC时间）。
  ssl_validated
    boolean    SSL证书是否有效。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_name": "redis-553a2516-b865-4159-b774-204dc0a36e37.dcs.example.com:6379",
  "enabled": true,
  "ip": "192.168.0.5",
  "port": "6379",
  "ssl_expired_at": "2022-06-15T02:21:18.669Z",
  "ssl_validated": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4201",
  "error_msg": "Do not support SSL."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DCS.5010",
  "error_msg": "Failed to operate SSL in database."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
