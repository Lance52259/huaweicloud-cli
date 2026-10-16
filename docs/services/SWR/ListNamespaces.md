# ListNamespaces

查询组织列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/namespaces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --filter
    optional    string    query    应填写namespace::{namespace}|mode::{mode}。其中{namespace}是组织名称，{mode}如果不设置，查看有权限的组织列表；设置为visible，查看可见的组织列表（部分组织：仓库有权限，组织没有权限）。
  --namespace
    optional    string    query    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
```

## 请求示例

```bash
hcloud SWR ListNamespaces --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  namespaces.[N].id
    integer    id
  namespaces.[N].name
    string    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  namespaces.[N].creator_name
    string    IAM用户名
  namespaces.[N].auth
    integer    用户权限。7表示管理权限，3表示编辑权限，1表示读取权限。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "namespaces": [
    {
      "auth": 7,
      "creator_name": "username",
      "id": 1422,
      "name": "group"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
