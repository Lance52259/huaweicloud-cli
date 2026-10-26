# DeleteAddonInstance

卸载插件实例

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`DELETE /v1/addons/{{id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --id
    required    string    path    插件实例id
  --cluster_id
    optional    string    query    cluster_id 为空时，使用 addonInstance 的 cluster_id；不为空时，需要校验addonInstance 的 cluster_id 和 query 中的是否相同
```

## 请求示例

```bash
hcloud UCS DeleteAddonInstance --cli-profile=profileName --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
