# ListRegisteredClusterVersions

查询支持接入UCS的集群版本列表

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/config/registeredclusterversions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud UCS ListRegisteredClusterVersions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N]
    array<string>    集群版本列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "versions": [
    "v1.19",
    "v1.20",
    "v1.21",
    "v1.22",
    "v1.23",
    "v1.24",
    "v1.25"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
