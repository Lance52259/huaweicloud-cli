# ListQuotas2

查询租户配额。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/graphs/quotas`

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
hcloud GES ListQuotas2/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    类型。
    
    取值范围：
    
    - "graph"
    - "backup"
    - "metadata"
  quotas.resources.[N].available
    integer    图的可用个数。
  quotas.resources.[N].edge_volume
    integer    边的可用个数。type为graph时此值有效。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "available": 10,
        "edge_volume": 7300,
        "type": "graph"
      },
      {
        "available": 100,
        "type": "backup"
      },
      {
        "available": 86,
        "type": "metadata"
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.7006",
  "error_msg": "An internal error occurs in the underlying service of the graph engine."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
