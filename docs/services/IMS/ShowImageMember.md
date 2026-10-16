# ShowImageMember

该接口主要用于镜像共享中查询某个镜像成员的详情。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/cloudimages/{{image_id}}/members/{{member_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_id
    required    string    path    镜像id
  --member_id
    required    string    path    成员id
```

## 请求示例

```bash
hcloud IMS ShowImageMember --cli-profile=profileName --project_id=value --image_id=value --member_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    共享状态
  created_at
    string    共享时间，格式为UTC时间
  updated_at
    string    更新时间，格式为UTC时间
  image_id
    string    镜像ID
  member_id
    string    成员ID
  schema
    string    共享视图
  member_type
    string    共享成员类型
  urn
    string    共享组织的URN，仅当member_type类型为organization时，才会返回urn字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2023-08-23T04:09:12Z",
  "image_id": "370befec-a369-475e-a224-44a45927a8fe",
  "member_id": "ou-qdjrky7i07higfa4f6reqv9etybmp4ng",
  "member_type": "organization",
  "schema": "/v2/schemas/member",
  "status": "accepted",
  "updated_at": "2023-08-23T04:09:12Z",
  "urn": "organizations::6c031a41eefc480bb60f20c003891fcd:ou:o-z5142zmm6p5cumsxralfljeb3qrwqamd/ou-qdjrky7i07higfa4f6reqv9etybmp4ng"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
