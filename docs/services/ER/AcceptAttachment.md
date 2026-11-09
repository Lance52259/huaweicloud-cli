# AcceptAttachment

接受共享连接创建

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/enterprise-router/{{er_id}}/attachments/{{attachment_id}}/accept`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --attachment_id
    required    string    path    连接ID
  --er_id
    required    string    path    企业路由器实例ID
```

## 请求示例

```bash
hcloud ER AcceptAttachment --cli-profile=profileName --project_id=value --attachment_id=value --er_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  attachment.name
    string    连接名字
  attachment.id
    string    连接ID
  attachment.description
    string    描述信息
  attachment.state
    string    连接状态:pending|available|modifying|deleting|deleted|failed|pending_acceptance|rejected|initiating_request|freezed
  attachment.created_at
    string    创建时间
  attachment.updated_at
    string    更新时间
  attachment.tags.[N].key
    string    标签键，最大长度36个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  attachment.tags.[N].value
    string    标签值，最大长度43个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  attachment.project_id
    string    项目ID
  attachment.resource_id
    string    内部连接关联的资源ID
  attachment.resource_type
    string    内部连接关联的资源类型:
    - vgw：云专线的虚拟网关
    - vpn：vpn网关
    - peering：对等连接，通过云连接CC加载不同区域的企业路由器来创建“对等连接（Peering）”连接
    - vpc：虚拟私有云
    -
  attachment.resource_project_id
    string    资源所属项目ID
  request_id
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "attachment": {
    "created_at": "2020-03-11T15:13:31Z",
    "description": "VPC连接,",
    "id": "6f83b848-8331-4271-ac0c-ef94b7686402,",
    "name": "vpc attachment,",
    "project_id": "0605767a9980d5762fbcc00b3537e757",
    "resource_id": "b715e131-3371-4e17-a2de-4f669e24439a",
    "resource_project_id": "0605767a9980d5762fbcc00b3537e751",
    "resource_type": "VPC",
    "state": "avaliable",
    "tags": null,
    "updated_at": "2020-03-11T15:13:31Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
