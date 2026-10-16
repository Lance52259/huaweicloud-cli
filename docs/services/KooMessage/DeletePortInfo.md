# DeletePortInfo

删除通道号。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`DELETE /v1/aim-sa/ports/{{port_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --port_id
    required    string    path    通道号ID。
```

## 请求示例

```bash
hcloud KooMessage DeletePortInfo --cli-profile=profileName --port_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.data.port
    string    通道号。
  data.data.port_type
    integer    通道号类型。
    - 1：普通
    - 3：前缀号段
    - 5：后缀号段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "data": {
      "port": "0611421",
      "port_type": 1
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
