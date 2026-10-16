# ChangeApplicationStatus

变更应用状态。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/application/v5.0/applications/{{id}}/change-status`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    应用ID。
  --application_status
    required    string    body    申请状态，取值范围：initialize，running，retired，change，deploy，pre_change，retireing。
  --display_name
    required    string    body    显示名称（长度1-64）。
  --name
    required    string    body    应用标识（长度1-64）。
  --description
    optional    string    body    描述信息。
  --enterprise_project_id
    optional    string    body    企业项目。
  --project_id
    optional    string    body    资源空间。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ChangeApplicationStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ChangeApplicationStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "application_status": "value",
    "description": "value",
    "display_name": "value",
    "enterprise_project_id": "value",
    "name": "value",
    "project_id": "value"
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ChangeApplicationStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
