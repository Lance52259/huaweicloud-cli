# ListApplicationInstances

查询应用列表 V2.0。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v5.0/applications`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --app_ids
    optional    string    query    指定appids。
  --architecture
    optional    string    query    应用平台（长度32）。
  --architecture_version
    optional    string    query    应用平台版本（长度0-32）。
  --can_operate
    optional    string    query    是否能操作。
  --display_name
    optional    string    query    应用显示名称（长度1-64）。
  --enterprise_project_id
    optional    string    query    企业项目（长度36）。
  --environment_group_id
    optional    string    query    环境组id（长度0-36）。
  --incharger
    optional    string    query    负责人（长度0-64）。
  --page_no
    optional    string    query    分页查询的起始位置，默认值为1。
  --page_size
    optional    string    query    分页查询，每页查询数据条数的最大值，1~100 ，默认值：10。
  --sort_key
    optional    string    query    排序字段（支持名称，默认按照创建时间排序）。
  --sort_order
    optional    string    query    排序方式（升序或者降序）。
  --status
    optional    string    query    应用的状态。1~36个字符。
  --type_id
    optional    string    query    应用类型ID（长度32）。
  --vdc_id
    optional    string    query    vdc id（长度36）。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListApplicationInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListApplicationInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "app_ids": "value",
    "architecture": "value",
    "architecture_version": "value",
    "can_operate": "value",
    "display_name": "value",
    "enterprise_project_id": "value",
    "environment_group_id": "value",
    "incharger": "value",
    "page_no": "value",
    "page_size": "value",
    "sort_key": "value",
    "sort_order": "value",
    "status": "value",
    "type_id": "value",
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListApplicationInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "application": [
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
        "name": "xxxxxx"
      },
      "version": "应用版本（长度0-64）"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
