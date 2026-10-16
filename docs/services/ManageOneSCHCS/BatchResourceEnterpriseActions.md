# BatchResourceEnterpriseActions

批量变更企业项目。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/v1.0/batch/enterprise/action`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --actionRequest.[N].action
    optional    string    body    资源操作
  --actionRequest.[N].cloud_infra_id
    optional    string    body    资源cloudInfraID
  --actionRequest.[N].enterprise_project_id
    optional    string    body    企业项目ID
  --actionRequest.[N].enterprise_project_name
    optional    string    body    企业项目名称
  --actionRequest.[N].project_id
    optional    string    body    资源空间
  --actionRequest.[N].region_id
    optional    string    body    区域ID
  --actionRequest.[N].resource_id
    optional    string    body    资源ID
  --actionRequest.[N].resource_name
    optional    string    body    资源名称
  --actionRequest.[N].resource_type
    optional    string    body    资源类型
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS BatchResourceEnterpriseActions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS BatchResourceEnterpriseActions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "actionRequest": [
      {
        "action": "value",
        "cloud_infra_id": "value",
        "enterprise_project_id": "value",
        "enterprise_project_name": "value",
        "project_id": "value",
        "region_id": "value",
        "resource_id": "value",
        "resource_name": "value",
        "resource_type": "value"
      }
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS BatchResourceEnterpriseActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
