# ListWorkspaceusers

获取工作空间用户信息

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/{{workspace_id}}/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间id
  --limit
    optional    string    query    数据条数限制
  --offset
    optional    string    query    偏移量
```

## 请求示例

```bash
hcloud DataArtsStudio ListWorkspaceusers --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    当前工作空间用户记录数
  total_page
    integer    查询结果总页数
  data.[N].id
    string    记录id
  data.[N].user_id
    string    用户id
  data.[N].user_name
    string    用户名
  data.[N].domain_id
    string    租户id
  data.[N].domain_name
    string    租户名
  data.[N].display_user_name
    string    租户名
  data.[N].domain_owner
    boolean    是否是空间所有者
  data.[N].description
    string    描述
  data.[N].workspace_id
    string    工作空间id
  data.[N].roles.[N].role_id
    string    角色id
  data.[N].roles.[N].role_code
    string    角色编码
  data.[N].roles.[N].role_name
    string    角色名称
  data.[N].roles.[N].description
    string    描述
  data.[N].create_time
    number    创建时间
  data.[N].create_user
    string    创建人员
  data.[N].update_time
    number    更新时间
  data.[N].update_user
    string    更新人员
  data.[N].type
    integer    用户类型，0用户，1用户组
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "create_time": 1661848298614,
      "create_user": "0833a573fe80d5401f6dc010a775569a",
      "description": null,
      "display_user_name": "ei_dayu_y00321344_01",
      "domain_id": "0833a5736980d53b0f22c0102ffcbfc0",
      "domain_name": "ei_dayu_y00321344_01",
      "domain_owner": true,
      "id": "8a94806d82ecb1520182ede0a4780003",
      "roles": [
        {
          "description": null,
          "role_code": "admin",
          "role_id": "r00001",
          "role_name": "管理员"
        }
      ],
      "type": 0,
      "updata_user": "0833a573fe80d5401f6dc010a775569a",
      "update_time": 1661848298614,
      "user_id": "0833a573fe80d5401f6dc010a775569a",
      "user_name": "ei_dayu_y00321344_01",
      "workspace_id": "1c97c55078d14e45a15ca7900ab75e63"
    }
  ],
  "total_page": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
