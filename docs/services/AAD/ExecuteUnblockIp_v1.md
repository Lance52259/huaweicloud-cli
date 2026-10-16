# ExecuteUnblockIp

解封IP

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`POST /v1/unblockservice/{{domain_id}}/unblock`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户id
  --ip
    required    string    body    ip地址
  --blocking_time
    optional    integer    body    用于查询IP的封堵时间
```

## 请求示例

```bash
hcloud AAD ExecuteUnblockIp/v1 --cli-profile=profileName --domain_id=value --ip=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    业务错误码
  message
    string    描述信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "200 OK",
  "message": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
