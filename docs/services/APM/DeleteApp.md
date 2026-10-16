# DeleteApp

该接口用于删除指定的组件。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`DELETE /v1/apm2/openapi/cmdb/apps/delete-app/{{application_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id，用于鉴权。
  --application_id
    required    integer    path    组件id。
```

## 请求示例

```bash
hcloud APM DeleteApp --cli-profile=profileName --x-business-id=1 --application_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ok
    string    返回ok的结果，表示删除成功。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{'ok'=\"ok\"}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
