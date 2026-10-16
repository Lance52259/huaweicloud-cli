# ListSharedRepoDetails

查询共享镜像列表详情

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v3/manage/shared-repositories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --shared_by
    required    string    query    self: 我共享的镜像。thirdparty: 他人共享给我的镜像
  --limit
    optional    integer    query    返回条数,默认返回100条记录，最多返回1000条。
  --marker
    optional    integer    query    分页查询时下一次查询的起始地址。
  --name
    optional    string    query    镜像仓库名称
  --namespace
    optional    string    query    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --status
    optional    boolean    query    查询他人共享给我的镜像是否已过期 false：共享已过期。true：正常
```

## 请求示例

1. 执行 `hcloud SWR ListSharedRepoDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListSharedRepoDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "marker": 1,
    "name": "value",
    "namespace": "value",
    "shared_by": "value",
    "status": true
  }
}
```

```bash
hcloud SWR ListSharedRepoDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  repos.[N].id
    integer    仓库ID
  repos.[N].name
    string    仓库名称
  repos.[N].category
    string    仓库类型（计划改造，每个镜像会有多个lable标示）
  repos.[N].description
    string    仓库描述信息
  repos.[N].size
    integer    仓库大小
  repos.[N].is_public
    boolean    仓库是否为公共仓库，值为true或false
  repos.[N].num_images
    integer    仓库中镜像个数，0 ~ 9223372036854775807
  repos.[N].num_download
    integer    仓库下载次数
  repos.[N].created_at
    string    仓库创建时间，UTC日期格式，时间为UTC标准时间，用户需要根据本地时间计算偏移量；如东8区需要+8:00
  repos.[N].updated_at
    string    仓库更新时间，UTC日期格式，时间为UTC标准时间，用户需要根据本地时间计算偏移量；如东8区需要+8:00
  repos.[N].domain_name
    string    仓库所属租户
  repos.[N].namespace_name
    string    租户的组织名称
  repos.[N].status
    boolean    查询他人共享镜像：共享是否过期 查询我共享的镜像：默认为false,无意义
  nextMarker
    integer    分页查询时,查询下一页数据的起始位置。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "nextMarker": 1,
  "repos": [
    {
      "category": "linux",
      "created_at": "2017-01-01T00:00:00Z",
      "domain_name": "test",
      "id": 1,
      "is_public": false,
      "name": "nginx",
      "namespace_name": "root",
      "num_download": 0,
      "num_images": 2,
      "size": 200977474,
      "status": true,
      "updated_at": "2017-09-11T03:00:02.542841141Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
