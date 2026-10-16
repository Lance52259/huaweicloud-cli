# AddVmsCallBack

用户根据要求创建智能信息基础版回执接口后，可以调用此接口进行注册。


- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim-basic/callbacks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --callback_url
    required    string    body    回调地址，必须是http或https开头的字符串，不能为空。
    
    > 建议使用https。
  --url_type
    required    integer    body    回调类型。
    
    - 0：发送状态回执
    - 1：上行消息回执
  --remark
    optional    string    body    备注。
```

## 请求示例

```bash
hcloud KooMessage AddVmsCallBack --cli-profile=profileName --callback_url=value --url_type=1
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "success",
  "status": "200"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
