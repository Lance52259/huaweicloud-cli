# NotifyResourceChange

资源变化通知，当资源的属性变动时，可能会改变资源归属的等级，进而可能导致合规结果的变化

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{domain_id}}/resources/notify`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud BCC NotifyResourceChange --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC NotifyResourceChange --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "capture_time": "2025-05-19T06:21:37.812Z",
    "checksum": "7f7b5f71d16d9b17c5c0233a3164a590e19356a9cfb1f861a1bf8bcdbfe0a8c1",
    "domain_id": "3e11d1ca792a47f2b1367fe4xxxxxxxx",
    "event_id": "969a5362af532440fd9be802a0dd06aa",
    "event_type": "CREATE",
    "resource": {
      "created": "2025-05-19T06:17:26Z",
      "ep_id": "string",
      "name": "auto_rep_from_9eec19a3-8484-4ac2-ba9c-ba89e869552e",
      "project_id": "1d9c62d1534b4f7394e4a0a363560826",
      "properties": {
        "{*}": "value"
      },
      "provisioning_state": "Succeeded",
      "region_id": "cn-southwest-242",
      "tags": {
        "{*}": "value"
      },
      "updated": "2025-05-19T06:21:34Z"
    },
    "resource_id": "2f2a1910-32a6-45b6-9f34-61a7779f8558",
    "resource_type": "cbr.backup",
    "sync_type": "DELTA"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BCC NotifyResourceChange --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
