# GlanceUpdateImageMember

用户接受或者拒绝共享镜像时，使用该接口更新镜像成员的状态。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`PUT /v2/images/{{image_id}}/members/{{member_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --image_id
    required    string    path    镜像id
  --member_id
    required    string    path    成员id
  --status
    required    string    body    镜像成员的状态。
    取值如下：
    accepted：表示接受共享镜像。接受后，该镜像在用户镜像列表中可见，用户可以使用该镜像创建云服务器。
    rejected：表示拒绝共享镜像。拒绝后，该镜像在用户镜像列表中不可见，但是，用户仍然可以使用该镜像创建云服务器。
  --vault_id
    optional    string    body    存储库ID。
    如果是CBR创建的整机镜像，则在接受该共享镜像时，为必选参数，需传入该值。
    存储库ID可以从云备份服务控制台获取，或者参考《云备份接口参考》的“查询存储库列表”章节查询。
```

## 请求示例

1. 执行 `hcloud IMS GlanceUpdateImageMember --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IMS GlanceUpdateImageMember --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "status": "value",
    "vault_id": "value"
  },
  "path": {
    "image_id": "value",
    "member_id": "value"
  }
}
```

```bash
hcloud IMS GlanceUpdateImageMember --cli-profile=profileName --cli-jsonInput=request.json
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
  "status": "accepted",
  "updated_at": "2016-09-01T02:37:11Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
