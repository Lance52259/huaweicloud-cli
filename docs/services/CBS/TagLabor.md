# TagLabor

智能问答返回的结果后，用户是否转人工。

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/qabots/{{qabot_id}}/requests/{{request_id}}/labor`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --qabot_id
    required    string    path    qabot编号，UUID格式。
  --request_id
    required    string    path    请求ID，由问答机器人会话生成。
```

## 请求示例

```bash
hcloud CBS TagLabor --cli-profile=profileName --project_id=value --qabot_id=value --request_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    调用成功时的返回请求ID。
    
    调用失败时无此字段。
  updated_time
    string    转人工的时间。格式为“yyyy-MM-dd THH:mm:ssZ”。其中，T指某个时间的开始；Z指UTC时间。
    
    调用失败时无此字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "303a0a00-c88a",
  "updated_time": "2017-02-07T17:34:02Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CBS.2344",
  "error_msg": "request to change not exist"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
