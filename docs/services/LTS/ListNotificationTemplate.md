# ListNotificationTemplate

该接口用于预览通知模板邮件格式

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/{{domain_id}}/lts/events/notification/templates/view`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain_id
    required    string    path    账号id，获取方式请参见：获取账号ID、项目ID、日志组ID、日志流ID（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
  --language
    required    string    body    语言 zh-cn中文，en-us英文
  --source
    required    string    body    来源，只能填LTS
  --templates
    required    string    body    邮件模板内容
```

## 请求示例

1. 执行 `hcloud LTS ListNotificationTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS ListNotificationTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "language": "value",
    "source": "value",
    "templates": "value"
  },
  "path": {
    "domain_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud LTS ListNotificationTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  template
    string    为一个html文本，需要进行相应的解析后展示
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "template": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
