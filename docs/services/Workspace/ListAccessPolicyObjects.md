# ListAccessPolicyObjects

该接口用于查询指定接入策略的应用对象。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/access-policy/{{access_policy_id}}/objects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --access_policy_id
    required    string    path    接入策略id。
  --limit
    optional    integer    query    每页数量,范围0-2000,默认10。
  --offset
    optional    integer    query    偏移量,范围0-1999,默认0。
```

## 请求示例

```bash
hcloud Workspace ListAccessPolicyObjects --cli-profile=profileName --project_id=value --access_policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_objects_list.[N].object_id
    string    黑名单中的对象id。
  policy_objects_list.[N].object_name
    string    对象名。
  policy_objects_list.[N].object_type
    string    对象类型。
    * USER： 用户
    * USERGROUP： 用户组
  policy_objects_list.[N].object_domain
    string    域名称。
  total
    integer    对象总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policy_objects_list": [
    {
      "object_id": "8ac225c2781edb0d01781edde3f4xxxx",
      "object_name": "test1",
      "object_type": "USER"
    },
    {
      "object_id": "8ac225c2781edb0d01781edde3f4xxxx",
      "object_name": "test2",
      "object_type": "USER"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
