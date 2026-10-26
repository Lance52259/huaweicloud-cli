# ListLinkAggregationGroup

查询链路聚合组详细信息列表

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/link-aggregation-groups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DC ListLinkAggregationGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ListLinkAggregationGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DC ListLinkAggregationGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
