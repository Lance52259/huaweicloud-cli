# UpdateResourceShare

修改资源共享实例的特定属性。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`PUT /v1/resource-shares/{{resource_share_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --resource_share_id
    required    string    path    资源共享实例的ID。
  --name
    required    string    body    资源共享实例的名称。
  --allow_external_principals
    optional    boolean    body    资源共享实例是否支持共享给组织外账号。
  --description
    optional    string    body    资源共享实例的描述。
```

## 请求示例

1. 执行 `hcloud RAM UpdateResourceShare --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM UpdateResourceShare --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "allow_external_principals": true,
    "description": "value",
    "name": "value"
  },
  "path": {
    "resource_share_id": "value"
  }
}
```

```bash
hcloud RAM UpdateResourceShare --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resource_share": {
    "allow_external_principals": true,
    "created_at": "2023-01-30T11:29:17.578Z",
    "description": "string",
    "id": "string",
    "name": "string",
    "owning_account_id": "string",
    "status": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "updated_at": "2023-01-30T11:29:17.578Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
