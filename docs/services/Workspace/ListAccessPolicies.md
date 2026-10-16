# ListAccessPolicies

该接口用于查询接入策略。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/access-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --access_control_type
    optional    string    query    接入策略控制类型
    * ACCESS_TYPE： 接入类型
    * IP_WHITE_LIST： IP白名单
  --limit
    optional    integer    query    每页数量,范围0-100,默认100。
  --offset
    optional    integer    query    偏移量,范围0-99,默认0。
```

## 请求示例

```bash
hcloud Workspace ListAccessPolicies --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policies.[N]
    array<string>    查询接入策略响应。
  total
    integer    策略总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policies": [
    {
      "blacklist_type": "INTERNET",
      "create_time": "2022-10-24T17:24:56.000+00:00",
      "policy_id": "8ac225c2781edb0d01781edde3f4xxxx",
      "policy_name": "PRIVATE_ACCESS"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
