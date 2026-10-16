# ShowClobDetail

获取原始数据详情。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/view/metric/get-clob-detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --clob_id
    required    string    body    clobId。
  --env_id
    required    integer    body    环境id。
```

## 请求示例

```bash
hcloud APM ShowClobDetail --cli-profile=profileName --x-business-id=1 --clob_id=value --env_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  clob_string
    string    clob详情。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clob_string": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
