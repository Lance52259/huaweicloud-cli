# ShowProxyIpgroup

查询代理实例访问控制

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/ipgroup`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --proxy_id
    required    string    path    数据库代理ID，严格匹配UUID规则。
```

## 请求示例

```bash
hcloud GaussDB ShowProxyIpgroup --cli-profile=profileName --project_id=value --instance_id=value --proxy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enable_ip_group": false,
  "ip_group": [
    {
      "id": "a4217ac4-12cd-4fb3-acfc-db4a4a1896ea",
      "ip_group": [
        {
          "description": "proxy ipgroup",
          "ip": "192.127.0.1"
        },
        {
          "description": "proxy ipgroup",
          "ip": "192.127.0.2"
        }
      ],
      "name": "PROXY-8c72c1b6985f414da0cfbc76ad7effc1po01_elbIpGroup"
    }
  ],
  "type": "black"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
