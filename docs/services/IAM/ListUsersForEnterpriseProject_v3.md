# ListUsersForEnterpriseProject

该接口可用于查询企业项目直接关联的用户。
该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3.0/OS-PERMISSION/enterprise-projects/{{enterprise_project_id}}/users`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    required    string    path    待查询企业项目ID。
```

## 请求示例

```bash
hcloud IAM ListUsersForEnterpriseProject/v3 --cli-profile=profileName --enterprise_project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  users.[N].domain_id
    string    授权用户所属账号ID。
  users.[N].id
    string    授权用户ID。
  users.[N].name
    string    授权用户名。
  users.[N].enabled
    boolean    授权用户是否启用，true表示启用，false表示停用，默认为true。
  users.[N].description
    string    授权用户描述信息。
  users.[N].policy_num
    integer    授权用户的策略数。
  users.[N].lastest_policy_time
    integer    用户最近与企业项目关联策略的时间（毫秒）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "users": [
    {
      "description": "IAMDescriptionA",
      "domain_id": "d78cbac186b744899480f25bd02...",
      "enabled": true,
      "id": "07667db96a00265f1fc0c003a...",
      "lastest_policy_time": 1589874427000,
      "name": "IAMUserA",
      "policy_num": 2
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
