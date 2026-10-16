# ListQuotas

查询租户的ESW实例配额

- 云服务：ESW（ESW）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/l2cg/quotas`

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
hcloud ESW ListQuotas --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    - 参数解释：配额类型。
    - 约束限制：不涉及。
    - 取值范围：instance。
    - 默认取值：不涉及。
  quotas.resources.[N].quota
    integer    - 参数解释：配额总量。
    - 约束限制：不涉及。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  quotas.resources.[N].used
    integer    - 参数解释：已使用配额。
    - 约束限制：不涉及。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  quotas.resources.[N].min
    integer    - 参数解释：配额总量的最小值。
    - 约束限制：不涉及。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  quotas.resources.[N].max
    integer    - 参数解释：配额总量的最大值。
    - 约束限制：不涉及。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
  request_id
    string    - 参数解释：请求的唯一标识。
    - 约束限制：UUID格式。
    - 取值范围：不涉及。
    - 默认取值：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "max": 1000,
        "min": 1,
        "quota": 21,
        "type": "instance",
        "used": 6
      }
    ]
  },
  "request_id": "e8592c6d29418fe3358ad2bfc3ad024f"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
