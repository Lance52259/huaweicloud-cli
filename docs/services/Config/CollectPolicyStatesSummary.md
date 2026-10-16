# CollectPolicyStatesSummary

查询用户的合规总结

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/policy-states/summary`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
  --tags.[N]
    optional    array<string>    query    标签列表
```

## 请求示例

1. 执行 `hcloud Config CollectPolicyStatesSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config CollectPolicyStatesSummary --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "tags.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud Config CollectPolicyStatesSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policy_assignments": [
    {
      "compliance_state": "NonCompliant",
      "policy_assignment": {
        "created": "2025-06-17T07:49:38.717Z",
        "created_by": "ServiceLinkedAgencyForRMSConforms",
        "custom_policy": null,
        "description": "配置变更：帐号下的所有CTS追踪器未追踪指定的OBS桶，视为“不合规”",
        "id": "68511e12374e70675172b9c1",
        "name": "cts-obs-bucket-track2-Q2E4Mw",
        "parameters": {
          "trackBucket": {
            "value": "rms"
          }
        },
        "period": "TwentyFour_Hours",
        "policy_assignment_type": "builtin",
        "policy_definition_id": "77982d0e4e8954e37d0f6919",
        "policy_filter": {
          "region_id": null,
          "resource_id": null,
          "resource_provider": null,
          "resource_type": null,
          "tag_key": null,
          "tag_value": null
        },
        "policy_filter_v2": null,
        "state": "Enabled",
        "tags": [
          {
            "key": "AAA",
            "value": "AAA"
          }
        ],
        "target_id": null,
        "target_type": null,
        "updated": "2025-06-17T07:49:38.717Z"
      },
      "results": {
        "assignment_details": null,
        "resource_details": {
          "compliant_count": 0,
          "non_compliant_count": 1
        }
      }
    }
  ],
  "results": {
    "assignment_details": {
      "compliant_count": 1,
      "non_compliant_count": 1
    },
    "resource_details": {
      "compliant_count": 503,
      "non_compliant_count": 527
    }
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
