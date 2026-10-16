# ResetCloudPhone

批量重置云手机，将云手机恢复出厂设置。该接口为异步接口。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cloud-phone/phones/batch-reset`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --phones.[N].phone_id
    required    string    body    云手机id。
  --image_id
    optional    string    body    云手机镜像。
  --phones.[N].factory_reset_enabled
    optional    boolean    body    是否恢复出厂设置，设为true 会在重置手机的基础上，清除手机所有历史属性配置记录。
  --phones.[N].property
    optional    string    body    云手机属性列表，为Json格式字符串。
```

## 请求示例

1. 执行 `hcloud CPH ResetCloudPhone --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH ResetCloudPhone --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "image_id": "value",
    "phones": [
      {
        "factory_reset_enabled": true,
        "phone_id": "value",
        "property": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CPH ResetCloudPhone --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  jobs.[N].phone_id
    string    云手机的唯一标识ID，云手机相关任务包含此字段。
  jobs.[N].job_id
    string    任务的唯一标识。
  jobs.[N].error_code
    string    错误码。
  jobs.[N].error_msg
    string    错误说明。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "job_id": "1564567b8bab40f34711234cb80d0123",
      "phone_id": "1234567b8bab40ffb711234cb80d0234"
    },
    {
      "error_code": "CPS.0004",
      "error_msg": "Parameter: phone_id is invalid.",
      "phone_id": "1678567b8bab40f93711234cb80d0764"
    }
  ],
  "request_id": "6837531fd3f54550927b930180a706bf"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
