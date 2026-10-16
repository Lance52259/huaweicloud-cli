# LogoffUserSession

用户会话注销。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/session/logoff`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud WorkspaceApp LogoffUserSession --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp LogoffUserSession --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "delay_time": 1,
    "message": "value",
    "message_type": 1,
    "session_ids": [
      {}
    ],
    "title": "value",
    "transaction_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp LogoffUserSession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
