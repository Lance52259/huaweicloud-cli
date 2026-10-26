# ListApprovalAttachments

附件列表信息查询

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/approval/v3.0/attachment`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --object_id
    required    string    query    附件对象所属的审批任务的审批对象id，参数最大长度64。
  --object_type
    required    string    query    附件对象所属的审批任务的审批对象类型，参数最大长度64。
  --file_name
    optional    string    query    附件对象的名称，参数最大长度512。
  --step_id
    optional    string    query    附件对象所属的审批任务的步骤id，参数最大长度64。
  --task_id
    optional    string    query    附件对象所属的审批任务id，参数最大长度64。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListApprovalAttachments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListApprovalAttachments --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "file_name": "value",
    "object_id": "value",
    "object_type": "value",
    "step_id": "value",
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListApprovalAttachments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attachments": [
    {
      "attachement_path": "cmp-sc-attachadm",
      "attachement_type": "png",
      "attachment_id": "ce86bca1-2891-4785-89d1-da525735fb03",
      "attachment_name": "test.png",
      "attachment_size": "64000",
      "create_time": "1722824467811",
      "delete_flag": false,
      "user_id": "5fdf33659cda437f8f41bde9ce23d110"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
