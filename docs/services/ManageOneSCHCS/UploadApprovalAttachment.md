# UploadApprovalAttachment

上传附件

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/moapprovalwebsite/v3.0/attachment`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --object_id
    required    string    query    附件对象所属的审批任务的审批对象id，支持最多10个id使用逗号连接。
  --object_type
    required    string    query    附件对象所属任务的审批对象类型。
  --tiFile
    optional    file    formData    文件(二进制)，参数名tiFile仅做参考，可自定义。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS UploadApprovalAttachment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UploadApprovalAttachment --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "formData": {
    "tiFile": "path/to/file"
  },
  "query": {
    "object_id": "value",
    "object_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS UploadApprovalAttachment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attachment_id": "06a47945-1d36-4b03-8e6e-3bd3209ed3dd",
  "attachment_name": "example.txt",
  "attachment_size": 0,
  "create_time": 0,
  "delete_flag": false
}
```

## 常见错误码

该云服务暂无内置错误码数据。
