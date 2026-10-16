# ShowAccessDomain

判断共享租户是否存在

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/namespaces/{{namespace}}/repositories/{{repository}}/access-domains/{{access_domain}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --access_domain
    required    string    path    共享帐号
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --repository
    required    string    path    镜像仓库名称
```

## 请求示例

```bash
hcloud SWR ShowAccessDomain --cli-profile=profileName --access_domain=value --namespace=value --repository=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  exist
    boolean    true：存在；false：不存在
  namespace
    string    组织名称
  repository
    string    镜像仓库名称
  access_domain
    string    共享帐号名
  permit
    string    权限
  deadline
    string    截止时间
  description
    string    描述
  creator_id
    string    创建者ID
  creator_name
    string    创建者名称
  created
    string    镜像创建时间，UTC时间格式，时间为UTC标准时间
  updated
    string    镜像更新时间，UTC时间格式，时间为UTC标准时间
  status
    boolean    是否过期，true：有效；false：过期
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_domain": "xxx",
  "created": "2021-06-10T08:14:42.56632Z",
  "creator_id": "0504186e6a8010e01f3ec009a7279baa",
  "creator_name": "xxx",
  "deadline": "2021-10-01T16:00:00Z",
  "description": "description",
  "exist": true,
  "namespace": "group",
  "permit": "read",
  "repository": "busybox",
  "status": true,
  "updated": "2021-06-10T08:14:42.566325Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
