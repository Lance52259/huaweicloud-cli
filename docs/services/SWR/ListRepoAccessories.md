# ListRepoAccessories

获取共享仓的镜像的附件列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/{{tag}}/accessories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --repository
    required    string    path    镜像仓库名称
  --tag
    required    string    path    镜像版本
  --limit
    optional    integer    query    返回条数。如果不传该参数默认返回10条记录，最大支持100条记录
  --offset
    optional    integer    query    起始索引,默认值为0
```

## 请求示例

1. 执行 `hcloud SWR ListRepoAccessories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListRepoAccessories --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "namespace": "value",
    "repository": "value",
    "tag": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud SWR ListRepoAccessories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    附件总数
  accessories.[N].id
    integer    附件编号
  accessories.[N].domain_id
    string    附件所属的租户ID
  accessories.[N].namespace_name
    string    附件所属的组织
  accessories.[N].repo_name
    string    附件所属的仓库
  accessories.[N].sig_tag
    string    附件镜像的版本
  accessories.[N].sig_digest
    string    附件镜像的hash值
  accessories.[N].target_digest
    string    附件关联镜像的hash值
  accessories.[N].size
    integer    附件镜像的大小
  accessories.[N].type
    string    附件的类型
  accessories.[N].created_at
    string    创建时间
  accessories.[N].updated_at
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "accessories": [
    {
      "created_at": "2025-11-19T07:50:06.718359Z",
      "domain_id": "01234567891011121314151617181920",
      "id": 3,
      "namespace_name": "test-ns",
      "repo_name": "test_repo",
      "sig_digest": "sha256:a2e0c5543d8345cd7d8a59226edaefc6d757951721cdc1253e20a43b60138322",
      "sig_tag": "sha256-3be96609538ed33e2fc19ed8e3c9db2a4ecfe412ca658cb747f7881cb6e79c70.sig",
      "size": 502,
      "target_digest": "sha256:3be96609538ed33e2fc19ed8e3c9db2a4ecfe412ca658cb747f7881cb6e79c70",
      "type": "signature.cosign",
      "updated_at": "2025-11-19T07:50:06.718359Z"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
