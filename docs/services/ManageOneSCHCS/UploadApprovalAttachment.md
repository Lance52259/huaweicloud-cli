# UploadApprovalAttachment

上传附件

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/moapprovalwebsite/v3.0/attachment`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ManageOneSCHCS UploadApprovalAttachment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UploadApprovalAttachment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneSCHCS UploadApprovalAttachment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
