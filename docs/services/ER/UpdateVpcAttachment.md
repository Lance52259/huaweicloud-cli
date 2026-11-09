# UpdateVpcAttachment

修改VPC连接基本信息。

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/enterprise-router/{{er_id}}/vpc-attachments/{{vpc_attachment_id}}`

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
  --vpc_attachment.description
    optional    string    body    VPC连接描述信息，取值范围：最大长度36字节，带“-”连字符的UUID格式
  --vpc_attachment.name
    optional    string    body    VPC连接名称，取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ER UpdateVpcAttachment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER UpdateVpcAttachment --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "vpc_attachment": {
      "description": "",
      "name": "vpc new att"
    }
  },
  "path": {
    "er_id": "value",
    "project_id": "value",
    "vpc_attachment_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ER UpdateVpcAttachment --cli-profile=profileName --cli-jsonInput=request.json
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
    "auto_create_vpc_routes": false,
    "created_at": "2020-03-11T15:13:31Z",
    "id": "3b9724e9-49ec-4d21-9191-3d703133b910",
    "name": "new-vpc-attach",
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
