# CreateResourceShare

创建一个资源共享实例。您可以指定需要共享的资源列表，资源使用者列表，以及授予资源使用者的权限列表。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`POST /v1/resource-shares`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --name
    required    string    body    资源共享实例的名称。
  --allow_external_principals
    optional    boolean    body    资源共享实例是否支持共享给组织外账号。
  --description
    optional    string    body    资源共享实例的描述。
  --permission_ids.[N]
    optional    array<string>    body    资源共享实例关联的RAM权限列表。一种资源类型只能关联一个RAM权限。如果您没有指定权限ID，RAM将自动为每个资源类型关联默认权限。
  --principals.[N]
    optional    array<string>    body    资源共享实例关联的一个或多个资源使用者的列表。
  --resource_urns.[N]
    optional    array<string>    body    资源共享实例关联的一个或多个共享资源URN的列表。
  --tags.[N].key
    optional    string    body    标签"键"的标识符或名称。
  --tags.[N].value
    optional    string    body    标签"键"对应的"值"。您可以将标签的值设置为空字符串，但不能设置为null。
```

## 请求示例

1. 执行 `hcloud RAM CreateResourceShare --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM CreateResourceShare --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "allow_external_principals": true,
    "description": "value",
    "name": "value",
    "permission_ids": [
      {}
    ],
    "principals": [
      {}
    ],
    "resource_urns": [
      {}
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  }
}
```

```bash
hcloud RAM CreateResourceShare --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "resource_share": {
    "allow_external_principals": true,
    "created_at": "2022-09-27T03:14:08.883Z",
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
    "updated_at": "2022-09-27T03:14:08.883Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
