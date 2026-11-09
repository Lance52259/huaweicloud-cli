# AssociateResourceSharePermission

为资源共享实例中包含的资源类型绑定或替换共享资源权限。 对于资源共享实例中的每一种资源类型，您可以设置唯一权限。仅当资源共享实例中当前没有该资源类型的资源时，您才能绑定新的共享资源权限。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`POST /v1/resource-shares/{{resource_share_id}}/associate-permission`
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
  --permission_id
    required    string    body    共享资源权限的ID。
  --replace
    optional    boolean    body    指定特定的权限替换或绑定到与资源共享实例关联的现有资源类型。设置为"true"可将相同的资源类型的权限替换为当前权限。设置为"false"将权限绑定到当前资源类型。默认值为"false"。资源共享实例中的每个资源类型只能绑定一个权限。如果资源共享实例中已具有指定资源类型的权限，并且将"replace"设置为"false"，则操作返回错误。这有助于防止意外覆盖权限。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RAM AssociateResourceSharePermission --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM AssociateResourceSharePermission --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "permission_id": "string",
    "replace": true
  },
  "path": {
    "resource_share_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RAM AssociateResourceSharePermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
