# ListSourceIp

查询回源ip列表

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/source-ip`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud AAD ListSourceIp/v2 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ips.[N].data_center
    string    数据中心
  ips.[N].isp
    string    线路
  ips.[N].ip.[N]
    array<string>    实例ip
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ips": [
    {
      "data_center": "virtualized",
      "ip": [
        "1.1.1.1/24"
      ],
      "isp": "bgp"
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
