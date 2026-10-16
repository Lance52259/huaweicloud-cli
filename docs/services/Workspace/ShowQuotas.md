# ShowQuotas

Console Framework和WKSDesktopManager调用该接口查询租户配额。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud Workspace ShowQuotas --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N]
    array<string>    配额资源，不包含最大最小限制值。
  site_quotas.[N]
    array<string>    单个站点的配额。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 10,
        "type": "general_instances",
        "used": 3
      },
      {
        "quota": 500,
        "type": "volumes",
        "used": 33
      },
      {
        "quota": 21500,
        "type": "volume_gigabytes",
        "unit": "GB",
        "used": 2090
      },
      {
        "quota": 80,
        "type": "cores",
        "used": 10
      },
      {
        "quota": 100,
        "type": "Memory",
        "unit": "GB",
        "used": 19
      },
      {
        "quota": 10,
        "type": "gpu_instances",
        "used": 0
      },
      {
        "quota": 3000,
        "type": "users",
        "used": 29
      },
      {
        "quota": 10,
        "type": "policy_groups",
        "used": 0
      },
      {
        "quota": 80,
        "type": "Cores",
        "used": 0
      }
    ]
  },
  "site_quotas": [
    {
      "resources": [
        {
          "quota": 50,
          "type": "gpu_instances",
          "used": 0
        },
        {
          "quota": 500,
          "type": "ies_instances",
          "used": 0
        }
      ],
      "site_id": 147258369
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
