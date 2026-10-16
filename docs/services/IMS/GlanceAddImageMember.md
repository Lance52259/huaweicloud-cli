# GlanceAddImageMember

用户共享镜像给其他用户时，使用该接口向该镜像成员中添加接受镜像用户的项目ID。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`POST /v2/images/{{image_id}}/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --image_id
    required    string    path    镜像id
  --member
    required    string    body    镜像成员。取值为目标用户的项目ID。
```

## 请求示例

```bash
hcloud IMS GlanceAddImageMember --cli-profile=profileName --image_id=value --member=value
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
    string    共享组织的URN,仅当member_type类型为organization时，才会返回urn字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2016-09-01T02:05:14Z",
  "image_id": "d164b5df-1bc3-4c3f-893e-3e471fd16e64",
  "member_id": "edc89b490d7d4392898e19b2deb34797",
  "schema": "/v2/schemas/member",
  "status": "pending",
  "updated_at": "2016-09-01T02:05:14Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
