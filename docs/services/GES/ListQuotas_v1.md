# ListQuotas

查询租户配额。

- 云服务：GES（GES）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/graphs/quotas`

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
hcloud GES ListQuotas/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  errorMessage
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误信息。
  errorCode
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误码。
  quotas.resources.[N].type
    string    类型。
    
    取值范围：
    - "graph"
    - "backup"
    - "metadata"
  quotas.resources.[N].available
    integer    图的可用个数。
  quotas.resources.[N].edgeVolume
    integer    边的可用个数。type为graph时此值有效。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "available": 1,
        "edgeVolume": 178800,
        "type": "graph"
      },
      {
        "available": 7,
        "type": "backup"
      },
      {
        "available": 13,
        "type": "metadata"
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
