# ShowQuota

查询资源的配额相关信息。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sdrs/quotas`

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
hcloud SDRS ShowQuota --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    资源类型server_groups：表示保护组资源类型。replications：表示复制对资源类型。
  quotas.resources.[N].used
    integer    已经使用的资源个数。
  quotas.resources.[N].quota
    integer    资源配额。-1：表示无穷大。
  quotas.resources.[N].min
    integer    设置该资源配额允许的最小值。
  quotas.resources.[N].max
    integer    设置该资源配额允许的最大值。-1：表示无穷大。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "max": -1,
        "min": 0,
        "quota": 50,
        "type": "server_groups",
        "used": 10
      },
      {
        "max": -1,
        "min": 0,
        "quota": 100,
        "type": "replications",
        "used": 1
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
