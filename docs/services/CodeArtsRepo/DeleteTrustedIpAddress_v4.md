# DeleteTrustedIpAddress

删除仓库ip白名单

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`DELETE /v4/projects/{{id}}/trusted-ip-addresses/{{ip_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --id
    required    integer    path    **参数解释：**
    仓库id，代码仓首页，Repository ID后的数字Id。
  --ip_id
    required    integer    path    **参数解释：**
    ip白名单id。
```

## 请求示例

```bash
hcloud CodeArtsRepo DeleteTrustedIpAddress/v4 --cli-profile=profileName --id=1 --ip_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释：**
    状态码。
    - success，表示接口请求成功。
    - fail，表示接口请求失败。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "success"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
