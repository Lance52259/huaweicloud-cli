# ShowQuotaOfTenant

查询租户默认可以创建的实例数和总内存的配额限制，以及可以申请配额的最大值和最小值。不同的租户在不同的区域配额可能不同。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/quota`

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
hcloud DCS ShowQuotaOfTenant --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].unit
    string    资源的计数单位。
    - 当type为instance时，无单位。
    - 当type为ram时，单位为GB。
  quotas.resources.[N].min
    integer    - 当type为instance时，表示可申请实例配额的最小值。
    - 当type为ram时，表示可申请内存配额的最小值。
  quotas.resources.[N].max
    integer    - 当type为instance时，表示可申请实例配额的最大值。
    - 当type为ram时，表示可申请内存配额的最大值。
  quotas.resources.[N].quota
    integer    可以创建的实例最大数和总内存的配额限制。
  quotas.resources.[N].used
    integer    已创建的实例个数和已使用的内存配额。
  quotas.resources.[N].type
    string    支持instance、ram两种。
    - instance表示实例配额。
    - ram表示内存配额。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "max": 10,
        "min": 1,
        "quota": 10,
        "type": "instance",
        "unit": {},
        "used": 3
      },
      {
        "max": 800,
        "min": 1,
        "quota": 800,
        "type": "ram",
        "unit": "GB",
        "used": 22
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
