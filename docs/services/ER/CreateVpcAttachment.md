# CreateVpcAttachment

给ER实例创建VPC连接。

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/enterprise-router/{{er_id}}/vpc-attachments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Client-Token
    optional    string    header    幂等性标识
  --er_id
    required    string    path    企业路由器实例ID
  --vpc_attachment.name
    required    string    body    VPC连接名字，取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --vpc_attachment.virsubnet_id
    required    string    body    VPC子网id，取值范围：最大长度36字节，带“-”连字符的UUID格式
  --vpc_attachment.vpc_id
    required    string    body    VPC的id，取值范围：最大长度36字节，带“-”连字符的UUID格式
  --vpc_attachment.auto_create_vpc_routes
    optional    boolean    body    默认为false，为true表示自动为vpc配置指向企业路由器的路由
  --vpc_attachment.description
    optional    string    body    描述信息，取值范围：0-255个字符，不能包含“<”和“>”
  --vpc_attachment.tags.[N].key
    optional    string    body    标签键，最大长度36个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，中文。
  --vpc_attachment.tags.[N].value
    optional    string    body    标签值，最大长度43个unicode字符，格式为大小写字母，数字，中划线“-”，下划线“_”，点“.”，中文。
```

## 请求示例

1. 执行 `hcloud ER CreateVpcAttachment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER CreateVpcAttachment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "vpc_attachment": {
      "auto_create_vpc_routes": true,
      "description": "value",
      "name": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "virsubnet_id": "value",
      "vpc_id": "value"
    }
  },
  "path": {
    "er_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ER CreateVpcAttachment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9",
  "vpc_attachment": {
    "auto_create_vpc_routes": false,
    "created_at": "2020-03-11T15:13:31Z",
    "id": "6f83b848-8331-4271-ac0c-ef94b7686402",
    "name": "vpc-atta",
    "project_id": "08d5a9564a704afda6039ae2babbef3c",
    "state": "pending",
    "updated_at": "2020-03-11T15:13:31Z",
    "virsubnet_id": "0605767a9980d5762fbcc00b3537e757",
    "vpc_id": "b715e131-3371-4e17-a2de-4f669e24439a"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
