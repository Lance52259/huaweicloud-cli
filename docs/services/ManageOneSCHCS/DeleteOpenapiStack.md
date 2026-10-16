# DeleteOpenapiStack

北向调用场景删除实例。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/vapp/v3.0/instances/{{stack_id}}/deletion`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --stack_id
    required    string    path    实例ID。
  --force_delete
    optional    boolean    body    如果自定义的删除操作实施失败，是否强制删除实例。true：强制删除，false：不强制删除。不传该字段时默认为false。
  --params
    optional    string    body    删除实例参数信息，有自定义的删除操作时需要传该参数，JSON结构，最大长度3M。
  --retain_cloud_resource
    optional    boolean    body    删除资源方式。true：保留资源，false：删除资源。不传该字段时默认为false。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS DeleteOpenapiStack --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS DeleteOpenapiStack --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "force_delete": true,
    "params": "value",
    "retain_cloud_resource": true
  },
  "path": {
    "stack_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS DeleteOpenapiStack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "history_task_id": "8e543144-5545-4582-903f-197614278209"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
