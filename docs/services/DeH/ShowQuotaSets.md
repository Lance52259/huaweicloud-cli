# ShowQuotaSets

该接口用于查询租户的专属主机配额。

- 云服务：DeH（DeH）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/quota-sets/{{tenant_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --tenant_id
    required    string    path    租户ID。
    
    可以从专属主机控制台查询，或者通过调用查询专属主机列表API获取。
  --resource
    optional    string    query    配额类别。
```

## 请求示例

```bash
hcloud DeH ShowQuotaSets --cli-profile=profileName --project_id=value --tenant_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quota_set.[N].resource
    string    配额类别。
  quota_set.[N].hard_limit
    integer    配额最大限制。
    
    “-1”表示资源配额不受限制。
  quota_set.[N].used
    integer    已使用配额数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quota_set": [
    {
      "hard_limit": 5,
      "resource": "c1",
      "used": 2
    },
    {
      "hard_limit": 5,
      "resource": "m1",
      "used": 0
    },
    {
      "hard_limit": 5,
      "resource": "h1",
      "used": 2
    },
    {
      "hard_limit": 5,
      "resource": "d1",
      "used": 2
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
