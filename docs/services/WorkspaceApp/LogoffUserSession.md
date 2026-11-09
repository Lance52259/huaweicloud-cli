# LogoffUserSession

用户会话注销。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/session/logoff`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --delay_time
    required    integer    body    延迟多长时间注销会话， 单位：秒。
  --message_type
    required    integer    body    客户端弹框级别，代表给会话发消息时的严重程度（比如info、warning、error级别） 0->info; 1-> warn; 2->serious。
  --session_ids.[N]
    required    array<string>    body    会话信息id列表。
  --message
    optional    string    body    客户端弹框内容。
  --title
    optional    string    body    弹框标题。
  --transaction_id
    optional    string    body    事务id，用作客户端日志定位跟踪。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp LogoffUserSession --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp LogoffUserSession --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "delay_time": 10,
    "message": "会话注销",
    "message_type": 1,
    "session_ids": [
      {}
    ],
    "title": "会话注销",
    "transaction_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp LogoffUserSession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
