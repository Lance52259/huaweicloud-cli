# ListQuotas

查询当前租户的配额，未特殊配置过的会返回默认配额。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    optional    string    query    指定查询资源类型的配额
```

## 请求示例

```bash
hcloud EG ListQuotas --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].name
    string    名称
  quotas.resources.[N].type
    string    配额类型
  quotas.resources.[N].max
    integer    配额最大值
  quotas.resources.[N].min
    integer    配额最小值
  quotas.resources.[N].quota
    integer    当前租户的配额
  quotas.resources.[N].used
    integer    当前租户已使用的配额
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
