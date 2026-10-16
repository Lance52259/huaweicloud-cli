# DeleteDesktopSubResources

桌面删除附属资源。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktop/delete-sub-resources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_ids.[N]
    required    array<string>    body    桌面ID列表。
  --sub_resource_type
    required    string    body    待删除附属资源类型。DESKTOP_SHARER：桌面协同资源。
  --order_id
    optional    string    body    订单ID。
```

## 请求示例

1. 执行 `hcloud Workspace DeleteDesktopSubResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace DeleteDesktopSubResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "desktop_ids": [
      {}
    ],
    "order_id": "value",
    "sub_resource_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace DeleteDesktopSubResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    创建云桌面总任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "3979904c-7beb-4f34-835f-2fa989a5550a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
