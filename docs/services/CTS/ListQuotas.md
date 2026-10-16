# ListQuotas

查询租户追踪器配额信息。

- 云服务：CTS（CTS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/quotas`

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
hcloud CTS ListQuotas --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].type
    string    quota资源类型。
  resources.[N].used
    integer    已使用的资源个数。
  resources.[N].quota
    integer    总资源个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "quota": 100,
      "type": "data_tracker",
      "used": 9
    },
    {
      "quota": 1,
      "type": "system_tracker",
      "used": 1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
