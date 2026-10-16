# ListLinkAggregationGroup

查询链路聚合组详细信息列表

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/link-aggregation-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id.[N]
    optional    array<string>    query    根据企业项目ID过滤资源实例
  --fields.[N]
    optional    array<string>    query    显示字段列表
  --id.[N]
    optional    array<string>    query    根据资源ID过滤实例
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    上一页最后一条资源记录的ID，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --sort_dir.[N]
    optional    array<string>    query    返回结果按照升序(asc)或降序(desc)排列，默认为asc
  --sort_key
    optional    string    query    排序字段。
```

## 请求示例

1. 执行 `hcloud DC ListLinkAggregationGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ListLinkAggregationGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key": "value"
  }
}
```

```bash
hcloud DC ListLinkAggregationGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "link_aggregation_groups": [
    {
      "admin_state_up": null,
      "apply_time": "2023-06-14T07:29:25.000Z",
      "create_time": "2023-06-14T07:29:25.000Z",
      "description": "to idc1",
      "device_id": "26.151.63.100",
      "enterprise_project_id": 0,
      "id": "a7c5ce8a-62a8-433e-94af-d1894effce59",
      "min_up_num": 1,
      "name": "Lag01-02",
      "public_border_group": null,
      "status": "DOWN",
      "tenant_id": "ed28c294165741faaeccab26913122a1",
      "work_mode": "Static"
    }
  ],
  "request_id": "9a4f4dfc4fb2fc101e65bba07d908535"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
