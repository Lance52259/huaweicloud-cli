# ListOperations

查询云服务的全量操作列表。

- 云服务：CTS（CTS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/operations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_type
    optional    string    query    事件对应的资源类型。传入该参数时，service_type必选。
  --service_type
    optional    string    query    事件对应的云服务类型。
```

## 请求示例

```bash
hcloud CTS ListOperations --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  operations.[N].service_type
    string    事件对应的云服务类型。
  operations.[N].resource_type
    string    事件对应的资源类型。
  operations.[N].operation_list.[N]
    array<string>    操作事件名称数组。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operations": [
    {
      "operation_list": [
        "updateTracker",
        "createTracker",
        "deleteTracker"
      ],
      "resource_type": "tracker",
      "service_type": "cts"
    },
    {
      "operation_list": [
        "updateNotification",
        "createNotification",
        "deleteNotification"
      ],
      "resource_type": "notification",
      "service_type": "cts"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
