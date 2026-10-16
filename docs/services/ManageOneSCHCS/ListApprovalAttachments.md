# ListApprovalAttachments

附件列表信息查询

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/approval/v3.0/attachment`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ManageOneSCHCS ListApprovalAttachments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListApprovalAttachments --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneSCHCS ListApprovalAttachments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
