# UpdateAttachment

修改连接基本信息。

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/enterprise-router/{{er_id}}/attachments/{{attachment_id}}`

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
  --attachment.description
    optional    string    body    连接描述信息，取值范围：最大长度36字节，带“-”连字符的UUID格式
  --attachment.name
    optional    string    body    连接名称，取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ER UpdateAttachment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER UpdateAttachment --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "attachment": {
      "description": "string",
      "name": "string"
    }
  },
  "path": {
    "attachment_id": "value",
    "er_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ER UpdateAttachment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

```json
{
  "attachment": {
    "created_at": "2020-03-11T15:13:31Z",
    "description": "attachment",
    "id": "b70aee08-c671-4cad-9fd5-7381d163bcc8",
    "name": "attachment",
    "project_id": "08d5a9564a704afda6039ae2babbef3c",
    "resource_id": "b715e131-3371-4e17-a2de-4f669e24439a",
    "resource_project_id": "0605767a9980d5762fbcc00b3537e757",
    "resource_type": "vpc",
    "state": "avaliable",
    "updated_at": "2020-03-11T15:13:31Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
