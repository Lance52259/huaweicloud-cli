# ListImageMembers

该接口用于共享镜像过程中，获取接受该镜像的成员列表。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/cloudimages/{{image_id}}/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_id
    required    string    path    镜像id
  --limit
    optional    integer    query    查询镜像成员列表时每页的数量。
  --marker
    optional    string    query    分页标识，用于查询下一页内容。
```

## 请求示例

```bash
hcloud IMS ListImageMembers --cli-profile=profileName --project_id=value --image_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  members.[N].status
    string    共享状态
  members.[N].created_at
    string    共享时间，格式为UTC时间
  members.[N].updated_at
    string    更新时间，格式为UTC时间
  members.[N].image_id
    string    镜像ID
  members.[N].member_id
    string    成员ID
  members.[N].schema
    string    共享视图
  members.[N].member_type
    string    共享成员类型
  members.[N].urn
    string    共享组织的URN，仅当member_type类型为organization时，才会返回urn字段。
  schema
    string    视图信息
  page_info.next_marker
    string    分页时，作为查询下一页的marker取值。
  page_info.current_count
    integer    当前分页记录数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "members": [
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
  ],
  "page_info": [
    {
      "current_count": 1,
      "next_marker": "MjcwMDA="
    }
  ],
  "schema": "/v2/schemas/members"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
