# ListAimCallbacks

用户注册回执接口之后，可以根据此接口查询所有已注册回执接口。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/aim/callbacks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud KooMessage ListAimCallbacks --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态码。
  message
    string    响应信息。
  data.[N].callback_url
    string    回调地址。
  data.[N].id
    string    注册回调的唯一标识ID。
  data.[N].url_type
    integer    回调类型。
    
    - 0：智能信息单条发送回调
    - 1：模板状态回调
    - 2：智能信息批量发送回调
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "callback_url": "https://www.xxxx.com/v1/send-resolve-status",
      "id": "1865d1ac-fa0d-468d-a18e-e05b73705f57",
      "url_type": 0
    }
  ],
  "message": "success",
  "status": "200"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
