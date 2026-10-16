# DeleteNotificationTemplate

该接口用于删除通知模板。

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/{{domain_id}}/lts/events/notification/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_id
    required    string    path    账号id，获取方式请参见：获取账号ID、项目ID、日志组ID、日志流ID（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
  --template_names.[N]
    required    array<string>    body    待删除模板名称数组
```

## 请求示例

1. 执行 `hcloud LTS DeleteNotificationTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS DeleteNotificationTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "template_names": [
      {}
    ]
  },
  "path": {
    "domain_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud LTS DeleteNotificationTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.2015",
  "error_msg": "delete template name is empty or projectId is null"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.2015",
  "error_msg": "Failed to delete notification template."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
