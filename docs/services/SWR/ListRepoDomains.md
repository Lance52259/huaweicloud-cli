# ListRepoDomains

获取共享帐号列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/namespaces/{{namespace}}/repositories/{{repository}}/access-domains`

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
hcloud SWR ListRepoDomains --cli-profile=profileName --namespace=value --repository=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].namespace
    string    组织
  [N].repository
    string    镜像仓库
  [N].access_domain
    string    共享租户名
  [N].permit
    string    权限
  [N].deadline
    string    截止时间
  [N].description
    string    描述
  [N].creator_id
    string    创建者ID
  [N].creator_name
    string    创建者名称
  [N].created
    string    镜像创建时间，UTC时间格式，时间为UTC标准时间，用户需要根据本地时间计算偏移量；如东8区需要+8:00
  [N].updated
    string    镜像更新时间，UTC时间格式，时间为UTC标准时间，用户需要根据本地时间计算偏移量；如东8区需要+8:00
  [N].status
    boolean    是否过期：true:有效；false:过期
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "access_domain": "swr",
    "created": "2017-04-08T14:12:23Z",
    "creator_id": "fb3f175c1fd146ab8cdae3272be6107b",
    "creator_name": "huawei",
    "deadline": "2018-10-01T16:00:00.000Z",
    "description": "description",
    "namespace": "huawei",
    "permit": "read",
    "repository": "paas",
    "status": false,
    "updated": "2017-04-13T21:01:11Z"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
