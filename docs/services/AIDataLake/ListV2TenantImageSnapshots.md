# ListV2TenantImageSnapshots

查询当前租户下的全部镜像快照列表。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/image-snapshots`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    **参数解释**：分页大小。
    **约束限制**：不涉及。
    **取值范围**：1~1000。
    **默认取值**：100。
  --offset
    optional    integer    query    **参数解释**：偏移量，表示从此偏移量开始查询。
    **约束限制**：不涉及。
    **取值范围**：0~1000000000。
    **默认取值**：0。
  --status
    optional    string    query    **参数解释**：镜像快照状态。
    **约束限制**：不涉及。
    **取值范围**：
      - Creating：创建中。
      - Available：可用。
      - Unavailable：不可用。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ListV2TenantImageSnapshots --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
