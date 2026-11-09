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
  --enterprise_project_id
    optional    array    query    根据企业项目ID过滤资源实例
  --fields
    optional    array    query    显示字段列表
  --id
    optional    array    query    根据资源ID过滤实例
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    上一页最后一条资源记录的ID，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --sort_dir
    optional    array    query    返回结果按照升序(asc)或降序(desc)排列，默认为asc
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
    "enterprise_project_id": [
      "value1"
    ],
    "fields": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "id"
    ]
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

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID
  link_aggregation_groups.[N].id
    string    链路聚合组的ID
  link_aggregation_groups.[N].tenant_id
    string    归属的租户的项目ID
  link_aggregation_groups.[N].name
    string    链路聚合组的名字
  link_aggregation_groups.[N].description
    string    链路聚合组的描述信息
  link_aggregation_groups.[N].work_mode
    string    链路聚合组的协商模式,手工模式和LACP模式
  link_aggregation_groups.[N].min_up_num
    integer    链路聚合组的活动的链路数的下限阈值，当前活动物理连接链路数目小于下限阈值时，链路聚合组的状态转为Down
  link_aggregation_groups.[N].device_id
    string    链路聚合组归属的设备ID
  link_aggregation_groups.[N].status
    string    链路聚合组的状态
  link_aggregation_groups.[N].admin_state_up
    boolean    链路聚合组的管理状态
  link_aggregation_groups.[N].enterprise_project_id
    string    链路聚合组归属的企业项目ID
  link_aggregation_groups.[N].apply_time
    string    链路聚合组申请时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  link_aggregation_groups.[N].create_time
    string    链路聚合组创建时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  link_aggregation_groups.[N].delete_time
    string    链路聚合组删除时间。采用UTC时间格式，格式为：yyyy-MM-ddTHH:mm:ss.SSSZ
  link_aggregation_groups.[N].public_border_group
    string    链路聚合组归属的可用区对应的边界组(public border group)
  page_info.previous_marker
    string    上一页的marker，值为资源的uuid
  page_info.current_count
    integer    当前列表中资源数量
  page_info.next_marker
    string    下一页的marker，值为资源的uuid，为空时表示最后一页
```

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
