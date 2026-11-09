# AssociateResourceShare

向资源共享实例绑定指定的资源使用者列表或共享资源列表。对于新增的共享资源，有权访问此资源共享实例的资源使用者获得该共享资源的访问权限。对于新增的资源使用者，获得对此资源共享实例中共享资源的访问权限。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`POST /v1/resource-shares/{{resource_share_id}}/associate`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --resource_share_id
    required    string    path    资源共享实例的ID。
  --principals.[N]
    optional    array<string>    body    指定与资源共享实例关联的一个或多个资源使用者的列表。
  --resource_urns.[N]
    optional    array<string>    body    指定与资源共享实例关联的一个或多个共享资源URN的列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RAM AssociateResourceShare --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM AssociateResourceShare --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "principals": [
      {}
    ],
    "resource_urns": [
      {}
    ]
  },
  "path": {
    "resource_share_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RAM AssociateResourceShare --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resource_share_associations.[N].associated_entity
    string    绑定的实体。这可以是共享资源的URN、账号ID、组织根的URN或OU的URN之一。
  resource_share_associations.[N].association_type
    string    绑定中包含的实体类型。
  resource_share_associations.[N].created_at
    string    绑定被创建的时间。
  resource_share_associations.[N].updated_at
    string    最后一次更新绑定的时间。
  resource_share_associations.[N].external
    boolean    标识资源使用者是否和共享的拥有者属于同一个组织
  resource_share_associations.[N].resource_share_id
    string    资源共享实例的ID。
  resource_share_associations.[N].resource_share_name
    string    资源共享实例的名称。
  resource_share_associations.[N].status
    string    绑定的当前状态。
  resource_share_associations.[N].status_message
    string    绑定的当前状态的描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resource_share_associations": [
    {
      "associated_entity": "string",
      "association_type": "string",
      "created_at": "2022-08-22T11:50:25.639Z",
      "external": true,
      "resource_share_id": "string",
      "resource_share_name": "string",
      "status": "string",
      "status_message": "string",
      "updated_at": "2022-08-22T11:50:25.639Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
