# ShowQuota

该API用于获取用户配额信息列表。

- 云服务：DLI（DLI）
- 接口版本：v1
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
hcloud DLI ShowQuota --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    是否成功
  quotas
    string    -
  quotas.resources
    array    -
  quotas.resources.max
    integer    配额的最大值
  quotas.resources.min
    integer    配额的最小值
  quotas.resources.quota
    integer    目前的配额
  quotas.resources.type
    string    -
  quotas.resources.used
    integer    已用的配额
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "quotas": {
    "resources": [
      {
        "max": 0,
        "min": 0,
        "quota": 0,
        "type": "string",
        "used": 0
      }
    ]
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
