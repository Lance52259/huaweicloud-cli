# NotifyResourceChange

资源变化通知，当资源的属性变动时，可能会改变资源归属的等级，进而可能导致合规结果的变化

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{domain_id}}/resources/notify`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID
  --domain_id
    required    string    body    账户ID
  --event_id
    required    string    body    事件ID
  --event_type
    required    string    body    事件类型：CREATE-创建，UPDATE-更新，DELETE-删除
  --resource_id
    required    string    body    资源ID
  --resource_type
    required    string    body    资源类型
  --capture_time
    optional    string    body    捕获时间
  --checksum
    optional    string    body    检验码
  --resource.created
    optional    string    body    资源创建时间
  --resource.ep_id
    optional    string    body    企业项目ID
  --resource.name
    optional    string    body    资源名称
  --resource.project_id
    optional    string    body    Openstack中的项目ID
  --resource.properties.{*}
    optional    object    body    资源详细属性
  --resource.provisioning_state
    optional    string    body    资源操作状态
  --resource.region_id
    optional    string    body    区域ID
  --resource.tags.{*}
    optional    string    body    资源标签
  --resource.updated
    optional    string    body    资源更新时间
  --sync_type
    optional    string    body    同步类型
```

## 请求示例

1. 执行 `hcloud BCC NotifyResourceChange --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC NotifyResourceChange --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "capture_time": "value",
    "checksum": "value",
    "domain_id": "value",
    "event_id": "value",
    "event_type": "value",
    "resource": {
      "created": "value",
      "ep_id": "value",
      "name": "value",
      "project_id": "value",
      "properties": {
        "{*}": "value"
      },
      "provisioning_state": "value",
      "region_id": "value",
      "tags": {
        "{*}": "value"
      },
      "updated": "value"
    },
    "resource_id": "value",
    "resource_type": "value",
    "sync_type": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud BCC NotifyResourceChange --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
