# UpdateVpcAttachment

修改VPC连接基本信息。

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/enterprise-router/{{er_id}}/vpc-attachments/{{vpc_attachment_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ER UpdateVpcAttachment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER UpdateVpcAttachment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "vpc_attachment": {
      "description": "value",
      "name": "value"
    }
  },
  "path": {
    "er_id": "value",
    "project_id": "value",
    "vpc_attachment_id": "value"
  }
}
```

```bash
hcloud ER UpdateVpcAttachment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
