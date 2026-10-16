# ShowUserRepositoryAuth

查询镜像权限

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/access`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --repository
    required    string    path    镜像仓库名称
```

## 请求示例

```bash
hcloud SWR ShowUserRepositoryAuth --cli-profile=profileName --namespace=value --repository=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    id
  name
    string    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  self_auth.user_id
    string    用户id，需要从IAM服务获取
  self_auth.user_name
    string    用户名，需要从IAM服务获取
  self_auth.auth
    integer    用户权限，7表示管理权限，3表示编辑权限，1表示读取权限
  others_auths.[N].user_id
    string    用户id，需要从IAM服务获取
  others_auths.[N].user_name
    string    用户名，需要从IAM服务获取
  others_auths.[N].auth
    integer    用户权限，7表示管理权限，3表示编辑权限，1表示读取权限
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": 1422,
  "name": "group",
  "others_auths": [
    {
      "auth": 7,
      "user_id": "fb3f175c1fd146ab8cdae3272be6107b",
      "user_name": "liugenping01"
    }
  ],
  "self_auth": {
    "auth": 7,
    "user_id": "3059e6b5562241fda3fa441cca6f228b",
    "user_name": "liugenping"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
