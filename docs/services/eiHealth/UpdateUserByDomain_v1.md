# UpdateUserByDomain

最终租户修改子用户

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/users/{{user_id}}/domain-change-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --user_id
    required    string    path    用户id
  --areacode
    optional    string    body    国家码，当且仅当重置手机号时传入空串。中国大陆为“0086”
  --email
    optional    string    body    用户邮箱，需符合邮箱格式
  --mobile
    optional    string    body    用户手机号，纯数字，长度小于等于32位，当且仅当重置手机号时传入空串。必须与国家码同时存在。
  --password
    optional    string    body    新密码，在8-32位之间支持用户自定义密码长度，至少包含以下四种字符中的两种： 大写字母、小写字母、数字和特殊字符。
```

## 请求示例

1. 执行 `hcloud eiHealth UpdateUserByDomain/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth UpdateUserByDomain/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "areacode": "value",
    "email": "value",
    "mobile": "value",
    "password": "value"
  },
  "path": {
    "project_id": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud eiHealth UpdateUserByDomain/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
