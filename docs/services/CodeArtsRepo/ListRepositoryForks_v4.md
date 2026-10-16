# ListRepositoryForks

获取仓库Fork列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`GET /v4/repositories/{{repository_id}}/forks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_id
    required    integer    path    **参数解释：**
    仓库的ID，通过[[查询用户所有仓库](https://support.huaweicloud.com/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[查询用户所有仓库](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[查询用户所有仓库](https://support.huaweicloud.com/intl/zh-cn/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[查询用户所有仓库](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[查询项目列表](tag:hcs,hcs_sm)接口查询项目列表获取。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    返回数量。
  --offset
    optional    integer    query    **参数解释：**
    偏移量，从0开始。
  --order_by
    optional    string    query    **参数解释：** 
    排序字段。
    **约束限制：** 
    必须为枚举值中的选项。
    **取值范围：** 
    - created_at，创建时间。
    - updated_at，更新时间。
    **默认取值：** 
    created_at。
  --sort
    optional    string    query    **参数解释：**
    排列顺序。
    **约束限制：**
    必须为枚举值中的选项。
    **取值范围：** 
    - asc
    - desc
    **默认取值：**
    desc。
  --view
    optional    string    query    **参数解释：**
     视图。
    **约束限制：** 
    必须为枚举值中的选项。
    **取值范围：** 
    - basic，基本信息。 
    - least，最简信息。
    **默认取值：** 
    least。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo ListRepositoryForks/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo ListRepositoryForks/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "sort": "value",
    "view": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListRepositoryForks/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "archived": false,
    "id": 2111851926,
    "name": "test",
    "path_with_namespace": "41bcec7bf2c84efea690e987ca98ee40/test",
    "product_id": "41bcec7bf2c84efea690e987ca98ee40",
    "product_name": "lhtest"
  },
  {
    "archived": false,
    "id": 2111965407,
    "name": "222",
    "path_with_namespace": "41bcec7bf2c84efea690e987ca98ee40/222",
    "product_id": "41bcec7bf2c84efea690e987ca98ee40",
    "product_name": "lhtest"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
