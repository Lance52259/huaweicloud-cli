# ListQuota

查询租户资源配额。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/edgeclouds/quotas`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud IEC ListQuota --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    资源类型。
  quotas.resources.[N].min
    integer    最小配额。
  quotas.resources.[N].max
    integer    最大配额。
  quotas.resources.[N].quota
    integer    资源的总配额。
  quotas.resources.[N].used
    integer    已用配额。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "max": 100000,
        "min": 0,
        "quota": 50,
        "type": "vpn",
        "used": 0
      },
      {
        "max": 100000,
        "min": 0,
        "quota": 50,
        "type": "vpc",
        "used": 22
      },
      {
        "max": 100000,
        "min": 0,
        "quota": 250,
        "type": "securityGroup",
        "used": 3
      },
      {
        "max": 100000,
        "min": 0,
        "quota": 250,
        "type": "subnet",
        "used": 150
      },
      {
        "max": 100000,
        "min": 0,
        "quota": 100,
        "type": "firewall",
        "used": 23
      },
      {
        "max": 100000,
        "min": 0,
        "quota": 50,
        "type": "shareBandwidth",
        "used": 13
      },
      {
        "max": 100000,
        "min": 0,
        "quota": 190,
        "type": "publicIp",
        "used": 55
      },
      {
        "max": 100000,
        "min": 0,
        "quota": 10000,
        "type": "securityGroupRule",
        "used": 81
      },
      {
        "max": 500,
        "min": 0,
        "quota": 100,
        "type": "image",
        "used": 8
      },
      {
        "max": 10000,
        "min": 0,
        "quota": 30,
        "type": "edgeclouds",
        "used": 22
      },
      {
        "max": 4096000,
        "min": 0,
        "quota": 8000,
        "type": "gigabyte",
        "used": 760
      },
      {
        "max": 20480,
        "min": 0,
        "quota": 120,
        "type": "instance",
        "used": 11
      },
      {
        "max": 100000,
        "min": 0,
        "quota": 100,
        "type": "volume",
        "used": 13
      },
      {
        "max": 204800,
        "min": 0,
        "quota": 1024,
        "type": "vcpu",
        "used": 88
      },
      {
        "max": 81920000,
        "min": 0,
        "quota": 5120000,
        "type": "ram",
        "used": 360448
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
