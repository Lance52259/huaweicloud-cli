# UnfreezePub

服务号解结，冻结服务号。需审核，审核通过生效。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim-sa/pubs/{{pub_id}}/unfreeze`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --pub_id
    required    string    path    服务号ID。
  --change_reason
    required    string    body    解冻原因。
```

## 请求示例

```bash
hcloud KooMessage UnfreezePub --cli-profile=profileName --pub_id=value --change_reason=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.pub_id
    string    服务号ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
