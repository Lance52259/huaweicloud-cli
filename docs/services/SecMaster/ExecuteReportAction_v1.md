# ExecuteReportAction

操作安全报告

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/reports/{{report_id}}/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --report_id
    required    string    path    报告ID
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --action
    required    string    body    API的动作支持send和download
  --email_cc
    optional    string    body    抄送人邮箱
  --email_content
    optional    string    body    邮件内容
  --email_title
    optional    string    body    邮件标题
  --email_to
    optional    string    body    收件人邮箱
  --page_config.height
    optional    integer    body    安全报告的高度
  --page_config.margin.bottom
    optional    integer    body    安全报告的下边距
  --page_config.margin.left
    optional    integer    body    安全报告的左边距
  --page_config.margin.right
    optional    integer    body    安全报告的右边距
  --page_config.margin.top
    optional    integer    body    安全报告的上边距
  --page_config.width
    optional    integer    body    安全报告的宽度
  --report_content
    optional    string    body    报告的base64编码
  --report_file_type
    optional    string    body    附件类型
  --report_page
    optional    string    body    安全报告Base64编码的内容
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster ExecuteReportAction/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ExecuteReportAction/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "download",
    "email_cc": "xx@xxx.com",
    "email_content": "content",
    "email_title": "tittle",
    "email_to": "xx@xxx.com",
    "page_config": {
      "height": 3344,
      "margin": {
        "bottom": 50,
        "left": 50,
        "right": 50,
        "top": 50
      },
      "width": 500
    },
    "report_content": "123",
    "report_file_type": "jpg",
    "report_page": "AAAAA"
  },
  "path": {
    "project_id": "value",
    "report_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster ExecuteReportAction/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释**:
    错误码
    **取值范围**:
    不涉及
  message
    string    **参数解释**:
    错误描述
    **取值范围**:
    不涉及
  file
    object    导出文件
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "message": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
