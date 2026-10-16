# ListRepositoryTag

查询镜像tag列表详情

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v3/manage/namespaces/{{namespace}}/repos/{{repository}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --repository
    required    string    path    镜像仓库名称
  --limit
    optional    integer    query    返回条数,默认返回100条，最多返回1000条数据。
  --marker
    optional    string    query    Start position of the cursor for querying the next page in pagination query.
  --order_column
    optional    string    query    按列排序，可设置为updated_at（按更新时间排序）或者tag（按照镜像版本排序）。注意：order_column和order_type参数需要配套使用。
  --order_type
    optional    string    query    排序类型，可设置为desc（降序）、asc（升序）。注意：order_column和order_type参数需要配套使用。
  --tag
    optional    string    query    镜像版本名。
  --with_manifest
    optional    boolean    query    是否返回镜像的manifest信息
```

## 请求示例

1. 执行 `hcloud SWR ListRepositoryTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListRepositoryTag --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "namespace": "value",
    "repository": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "order_column": "value",
    "order_type": "value",
    "tag": "value",
    "with_manifest": true
  }
}
```

```bash
hcloud SWR ListRepositoryTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].id
    integer    tag编号
  tags.[N].repo_id
    integer    仓库编号
  tags.[N].tag
    string    tag版本名称
  tags.[N].image_id
    string    镜像id
  tags.[N].manifest
    string    镜像manifest
  tags.[N].digest
    string    镜像hash值
  tags.[N].schema
    integer    docker协议版本，值为1或2
  tags.[N].path
    string    镜像pull地址，格式为swr.cn-north-1.myhuaweicloud.com/namespace/repository:tag
  tags.[N].internal_path
    string    cce集群内镜像pull路径，格式为 10.125.0.198:20202/namespace/repository:tag
  tags.[N].size
    integer    镜像大小，0 ~ 9223372036854775807
  tags.[N].is_trusted
    boolean    默认值为false
  tags.[N].created
    string    镜像创建时间，UTC时间格式，时间为UTC标准时间，用户需要根据本地时间计算偏移量；如东8区需要+8:00
  tags.[N].updated
    string    镜像更新时间，UTC时间格式，时间为UTC标准时间，用户需要根据本地时间计算偏移量；如东8区需要+8:00
  tags.[N].domain_id
    string    帐号ID
  tags.[N].tag_type
    integer    0：manifest类型；1：manifest list类型
  nextMarker
    string    下次分页查询时的起始位置。
  has_more
    boolean    表示分页查询时是否还有下一页
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "hash_more": true,
  "nextMarker": "9a909b",
  "tags": [
    {
      "created": "2018-07-06T06:18:55Z",
      "digest": "sha256:57b605845a6367c34bfb6ea6477f16852f59aa1861a2b51d10ab77ae0a1dc9c3",
      "domain_id": "050*****************6d70a9600",
      "id": 1,
      "image_id": "741f24a795d6d93d7c6edd11780d63c13e16c39615dd9d223378a57a836f2ee6",
      "internal_path": "10.125.0.198:20202/namespace/busybox:latest",
      "is_trusted": false,
      "manifest": "",
      "path": "swr.cn-north-1.myhuaweicloud.com/namespace/busybox:latest",
      "repo_id": 1,
      "schema": 2,
      "size": 1304902,
      "tag": "latest",
      "tag_type": 0,
      "updated": "2018-07-06T06:18:55Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
