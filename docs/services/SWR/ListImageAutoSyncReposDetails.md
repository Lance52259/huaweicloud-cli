# ListImageAutoSyncReposDetails

获取为当前镜像仓库所创建的所有自动同步任务。

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/sync_repo`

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
hcloud SWR ListImageAutoSyncReposDetails --cli-profile=profileName --namespace=value --repository=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].createdAt
    string    创建时间，UTC日期格式，时间为UTC标准时间，用户需要根据本地时间计算偏移量；如东8区需要+8:00
  [N].domainID
    string    租户ID
  [N].domainName
    string    租户名
  [N].id
    integer    ID
  [N].namespace
    string    组织名
  [N].override
    boolean    是否覆盖
  [N].remoteNamespace
    string    目的组织
  [N].remoteRegionId
    string    目的region
  [N].repoName
    string    仓库名
  [N].syncAuto
    boolean    自动同步
  [N].updatedAt
    string    更新时间，UTC日期格式，时间为UTC标准时间，用户需要根据本地时间计算偏移量；如东8区需要+8:00
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "createdAt": "2020-04-17T02:11:03.53183Z",
    "domainID": "8b1e81************************633fb",
    "domainName": "p*********59",
    "id": 45,
    "namespace": "test",
    "override": true,
    "remoteNamespace": "sdsad",
    "remoteRegionId": "cn-north-1",
    "repoName": "grpc-helloworld",
    "syncAuto": true,
    "updatedAt": "2020-04-17T02:11:03.531831Z"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
