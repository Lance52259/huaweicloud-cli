# ListSharedReposDetails

查询共享镜像列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/shared-repositories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --center
    required    string    query    self: 我共享的镜像。thirdparty: 他人共享给我的镜像
  --filter
    optional    string    query    应填写 center::{center}|name::{name}|limit::{limit}|offset::{offset}|namespace::{namespace}|order_column::{order_column}|order_type::{order_type} ,其中
    {center}可选为self: 我共享的镜像。thirdparty: 他人共享给我的镜像，namespace为组织名称，name为镜像仓库名称，
    {limit}为返回条数,{offset}为起始索引,{order_column}为按列排序，可设置为name、updated_time、tag_count,{order_type}为排序类型，可设置为desc（降序）、asc（升序）
  --limit
    optional    string    query    返回条数。注意：offset和limit参数需要配套使用。
  --name
    optional    string    query    镜像仓库名称
  --namespace
    optional    string    query    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --offset
    optional    string    query    起始索引。注意：offset和limit参数需要配套使用。
  --order_column
    optional    string    query    按列排序，可设置为updated_at（按更新时间排序）。注意：order_column和order_type参数需要配套使用。
  --order_type
    optional    string    query    排序类型，可设置为desc（降序）、asc（升序）。注意：order_column和order_type参数需要配套使用。
```

## 请求示例

1. 执行 `hcloud SWR ListSharedReposDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListSharedReposDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "center": "value",
    "filter": "value",
    "limit": "value",
    "name": "value",
    "namespace": "value",
    "offset": "value",
    "order_column": "value",
    "order_type": "value"
  }
}
```

```bash
hcloud SWR ListSharedReposDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].name
    string    仓库名称
  [N].category
    string    仓库类型（计划改造，每个镜像会有多个lable标示）
  [N].description
    string    仓库描述信息
  [N].size
    integer    仓库大小
  [N].is_public
    boolean    仓库是否为公共仓库，值为true或false
  [N].num_images
    integer    仓库中镜像个数，0 ~ 9223372036854775807
  [N].num_download
    integer    仓库下载次数
  [N].created_at
    string    仓库创建时间，UTC日期格式，时间为UTC标准时间，用户需要根据本地时间计算偏移量；如东8区需要+8:00
  [N].updated_at
    string    仓库更新时间，UTC日期格式，时间为UTC标准时间，用户需要根据本地时间计算偏移量；如东8区需要+8:00
  [N].logo
    string    仓库logo地址（暂时未用）
  [N].url
    string    仓库logo图片的URL，URL格式。（暂时未用）
  [N].path
    string    镜像pull路径，格式为 swr.cn-north-1.myhuaweicloud.com/namespace/repository
  [N].internal_path
    string    镜像pull路径，格式为 10.125.0.198:20202/namespace/repository
  [N].domain_name
    string    租户名
  [N].namespace
    string    租户的组织名称
  [N].tags.[N]
    array<string>    镜像版本列表
  [N].status
    boolean    查询他人共享镜像：共享是否过期 查询我共享的镜像：默认为false,无意义
  [N].total_range
    integer    总记录条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "category": "other",
    "created_at": "2018-03-21T12:22:37Z",
    "description": "",
    "domain_name": "domian",
    "internal_path": "100.125.0.198:20202/namespace/huawei",
    "is_public": false,
    "logo": "",
    "name": "huawei",
    "namespace": "namespace",
    "num_download": 0,
    "num_images": 1,
    "path": "swr.cn-north-1.myhuaweicloud.com/namespace/huawei",
    "size": 115645792,
    "status": true,
    "tags": [
      "latest"
    ],
    "updated_at": "2018-03-21T12:22:37Z",
    "url": ""
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
