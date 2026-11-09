# ListNotificationTemplate

该接口用于预览通知模板邮件格式

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/{{domain_id}}/lts/events/notification/templates/view`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud LTS ListNotificationTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS ListNotificationTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "language": "zh-cn",
    "source": "LTS",
    "templates": "通知类型：${event_type};\n数量：${count};\n事件级别：${event_severity};\n事件名称：${event_name};\n发生时间：${starts_at};\n事件源：${resource_provider};\n资源类型：${resource_type};\n资源标识：${resources};\n可能原因：${alarm_probableCause_zh};\n附加信息：${message};\n修复建议：${alarm_fix_suggestion_zh};\nLTS数据：$.__results[0].query[0].name;"
  },
  "path": {
    "domain_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS ListNotificationTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
