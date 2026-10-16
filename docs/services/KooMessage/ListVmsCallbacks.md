# ListVmsCallbacks

查询所有已注册的智能信息基础版回执接口。


- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/aim-basic/callbacks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud KooMessage ListVmsCallbacks --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求状态，固定200。
  message
    string    状态描述。
  data.callbacks.[N].url_type
    integer    回调类型。
    
    - 0：发送状态回执
    - 1：上行消息回执
  data.callbacks.[N].callback_url
    string    回调地址。
  data.callbacks.[N].remark
    string    备注。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "callbacks": [
      {
        "callback_url": " https://www.xxxx.com/vms/reply-callback",
        "remark": "上行消息回执",
        "url_type": 1
      },
      {
        "callback_url": " https://www.xxxx.com/vms/send-callback",
        "remark": "发送状态回执",
        "url_type": 0
      }
    ]
  },
  "message": "success",
  "status": "200"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
