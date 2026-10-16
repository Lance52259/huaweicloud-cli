# DeleteTrustedIpAddress

删除仓库ip白名单

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`DELETE /v4/projects/{{id}}/trusted-ip-addresses/{{ip_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
