# ShowVpcAttachment

查询VPC连接详情

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-router/{{er_id}}/vpc-attachments/{{vpc_attachment_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --er_id
    required    string    path    企业路由器实例ID
  --vpc_attachment_id
    required    string    path    VPC连接ID
```

## 请求示例

```bash
hcloud ER ShowVpcAttachment --cli-profile=profileName --project_id=value --er_id=value --vpc_attachment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vpc_attachment.id
    string    VPC连接ID
  vpc_attachment.name
    string    VPC连接名称
  vpc_attachment.vpc_id
    string    VPC id
  vpc_attachment.virsubnet_id
    string    VPC子网id
  vpc_attachment.auto_create_vpc_routes
    boolean    默认为false,当设置true时，会自动为VPC配置10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16三条路由，下一跳指向企业路由器。
  vpc_attachment.state
    string    VPC连接状态:pending|available|modifying|deleting|deleted|failed|initiating_request|rejected|pending_acceptance|freezed
  vpc_attachment.created_at
    string    创建时间
  vpc_attachment.updated_at
    string    更新时间
  vpc_attachment.tags.[N].key
    string    标签键，最大长度36个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  vpc_attachment.tags.[N].value
    string    标签值，最大长度43个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
  vpc_attachment.description
    string    VPC连接描述信息
  vpc_attachment.project_id
    string    项目ID
  vpc_attachment.vpc_project_id
    string    vpc所属项目ID
  request_id
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "vpc_attachment": {
    "created_at": "2020-03-11T15:13:31Z",
    "id": "b70aee08-c671-4cad-9fd5-7381d163bcc8",
    "name": "vpc-attach",
    "project_id": "08d5a9564a704afda6039ae2babbef3c",
    "state": "available",
    "updated_at": "2020-03-11T15:13:31Z",
    "virsubnet_id": "0605767a9980d5762fbcc00b3537e757",
    "vpc_id": "b715e131-3371-4e17-a2de-4f669e24439a"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
