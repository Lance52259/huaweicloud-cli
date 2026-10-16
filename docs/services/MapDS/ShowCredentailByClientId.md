# ShowCredentailByClientId

校验SAS token的签名字符串，根据client_id查询对应的credential。

- 云服务：MapDS（MapDS）
- 接口版本：v1
- 请求方式：`GET /v1/map/credential`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --client_id
    required    string    query    参与签名的client_id，和credential一一对应。
```

## 请求示例

```bash
hcloud MapDS ShowCredentailByClientId --cli-profile=profileName --client_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "key": "xxxxxxxxxxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
