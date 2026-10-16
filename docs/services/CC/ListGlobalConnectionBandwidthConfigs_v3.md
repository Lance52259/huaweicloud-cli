# ListGlobalConnectionBandwidthConfigs

查询全域互联带宽租户配置信息。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/gcb/configs`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
```

## 请求示例

```bash
hcloud CC ListGlobalConnectionBandwidthConfigs/v3 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configs": {
    "bind_limit": 200,
    "charge_mode": [
      "bwd",
      95,
      "95avr"
    ],
    "crossborder": false,
    "gcb_type": [
      "Region",
      "SubArea",
      "Area",
      "TrsArea"
    ],
    "quotas": [
      {
        "quota": 99999999,
        "type": "gcb.size",
        "used": 3451
      },
      {
        "quota": 10000,
        "type": "gcb.count",
        "used": 16
      }
    ],
    "ratio_95peak_guar": 0,
    "services": [
      "GEIP",
      "CC",
      "GCN",
      "GSN"
    ],
    "size_range": [
      {
        "max": 300,
        "min": 2,
        "type": "bwd"
      }
    ],
    "sla_level": [
      "Pt",
      "Au",
      "Ag"
    ]
  },
  "request_id": "61126320a1802d5c6444f9d2d76526c2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
