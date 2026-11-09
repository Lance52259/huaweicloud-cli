# CreateResourceShare

创建一个资源共享实例。您可以指定需要共享的资源列表，资源使用者列表，以及授予资源使用者的权限列表。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`POST /v1/resource-shares`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud RAM CreateResourceShare --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM CreateResourceShare --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "allow_external_principals": true,
    "description": "string",
    "name": "string",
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
        "key": "string",
        "value": "string"
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RAM CreateResourceShare --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  resource_share.id
    string    资源共享实例的ID。
  resource_share.name
    string    资源共享实例的名称。
  resource_share.description
    string    资源共享实例的描述。
  resource_share.allow_external_principals
    boolean    资源共享实例是否支持共享给组织外账号。
  resource_share.owning_account_id
    string    资源共享实例的所有者ID。
  resource_share.status
    string    资源共享实例的状态。
  resource_share.tags.[N].key
    string    标签"键"的标识符或名称。
  resource_share.tags.[N].value
    string    标签"键"对应的"值"。您可以将标签的值设置为空字符串，但不能设置为null。
  resource_share.created_at
    string    创建资源共享实例的时间。
  resource_share.updated_at
    string    最后一次更新资源共享实例的时间。
```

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
