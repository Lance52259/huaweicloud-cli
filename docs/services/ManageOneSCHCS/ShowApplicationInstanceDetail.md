# ShowApplicationInstanceDetail

查询单个应用详情 V2.0。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v5.0/applications/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    应用ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowApplicationInstanceDetail --cli-profile=profileName --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "additional_attributes": [
    {
      "description": "qweqwe",
      "name": "qweqwe"
    }
  ],
  "app_member": [
    {
      "description": "负责人，实施人各最多3个",
      "email": "邮箱",
      "name": "姓名",
      "order_by": "顺序",
      "phone": "电话",
      "type": "类型,负责人-INCHARGER，实施人-SUPPORTER"
    }
  ],
  "architecture": "应用平台（长度1-32)",
  "architecture_version": "应用平台版本",
  "attachments": [
    {
      "file_size": 32444,
      "id": "04eb1aa1-2e00-44d2-b280-eab68c18b574",
      "name": "222222222222222.PNG"
    }
  ],
  "createTime": "1700208931000",
  "creator": "280851f6fb994d7bbfeda0934b4d32eb",
  "creator_name": null,
  "description": "应用描述（长度0-256）",
  "display_name": "显示名称（长度1-64）",
  "domain_id": "租户id",
  "enterprise_project": {
    "id": "aa9f63cf3238482da2c070fcfd752a73",
    "name": "xxxxxxxx"
  },
  "environment_group": {
    "id": "aa9f63cf3238482da2c070fcfd752a73",
    "name": "xxxxxxxx"
  },
  "id": "5877E6A7E7B73029950B72CF6E4620E6",
  "isApproveAdm": true,
  "isCancel": true,
  "modifyTime": null,
  "name": "应用标识（长度1-64）",
  "projects": [
    {
      "id": "aa9f63cf3238482da2c070fcfd752a73",
      "name": "cn-global-137_p1"
    }
  ],
  "sourceSystem": "SCApp",
  "status": "running",
  "tags": [
    {
      "key": "键",
      "value": "键值--最多10组"
    }
  ],
  "type": {
    "id": "6F0DD87E8B52347786D229EB1D1F1243",
    "name": "eerer"
  },
  "vdc": {
    "id": "9018fee7-bdb0-488f-8572-281bad5abfeb",
    "name": "xxxxxxx"
  },
  "version": "应用版本（长度0-64）"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
