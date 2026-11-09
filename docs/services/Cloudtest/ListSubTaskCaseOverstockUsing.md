# ListSubTaskCaseOverstockUsing

成功返回子任务用例数据积压信息

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/projects/{{service_id}}/dashboard/statistic/block`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --endTime
    required    integer    query    数据结束时间
  --label
    required    string    query    执行机标签
  --startTime
    required    integer    query    数据开始时间
  --executorType
    optional    string    query    执行机类型
  --locationId
    optional    string    query    执行机所属区域id
  --pageNum
    optional    integer    query    分页当前页码
  --pageSize
    optional    integer    query    分页大小(分页参数只要有一个为空即不做分页)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListSubTaskCaseOverstockUsing --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListSubTaskCaseOverstockUsing --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "service_id": "value"
  },
  "query": {
    "endTime": 1,
    "executorType": "value",
    "label": "value",
    "locationId": "value",
    "pageNum": 1,
    "pageSize": 1,
    "startTime": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListSubTaskCaseOverstockUsing --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  end_row
    integer    当前页面最后一个元素在数据库中的行号
  has_next_page
    boolean    是否有下一页
  has_previous_page
    boolean    是否有前一页
  is_first_page
    boolean    是否为第一页
  is_last_page
    boolean    是否为最后一页
  list.[N].data_time
    string    查询时间
  list.[N].executor_type
    string    执行机类型
  list.[N].id
    string    UUID
  list.[N].label
    string    执行机标签
  list.[N].location_id
    string    执行机所属区域
  list.[N].subtaskcase_overstock_count
    integer    积压数量
  list.[N].test_service_id
    string    服务ID
  navigate_first_page
    integer    导航条上的第一页
  navigate_last_page
    integer    导航条上的最后一页
  navigate_pages
    integer    导航页码数
  navigatepage_nums.[N]
    array<integer>    所有导航页号
  next_page
    integer    下一页
  page_num
    integer    当前页
  page_size
    integer    每页的数量
  pages
    integer    总页数
  pre_page
    integer    前一页
  size
    integer    当前页的数量
  start_row
    integer    当前页面第一个元素在数据库中的行号
  total
    integer    总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "end_row": 0,
  "has_next_page": true,
  "has_previous_page": true,
  "is_first_page": true,
  "is_last_page": true,
  "list": [
    {
      "data_time": 1719215116000,
      "executor_type": "2",
      "id": "e7e1e7bb688f49aea0786157e58bf563",
      "label": "DEFAULT",
      "location_id": "cn-north-7",
      "subtaskcase_overstock_count": 2,
      "test_service_id": "a63plg6b415a499cb983c5e05600587f"
    }
  ],
  "navigate_first_page": 0,
  "navigate_last_page": 0,
  "navigate_pages": 0,
  "navigatepage_nums": [
    0
  ],
  "next_page": 0,
  "page_num": 1,
  "page_size": 2,
  "pages": 1,
  "pre_page": 0,
  "size": 0,
  "start_row": 0,
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
