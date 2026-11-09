# ListLinesUsing

查询仪表盘折线图数据

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v2/projects/{{service_id}}/dashboards/lines`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --end_time
    optional    integer    body    查询结束时间
  --page_num
    optional    integer    body    分页参数，页码
  --page_size
    optional    integer    body    分页参数，每页大小
  --start_time
    optional    integer    body    查询开始时间
  --task_ids.[N]
    optional    array<string>    body    任务Id列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListLinesUsing --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListLinesUsing --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": 1719218178292,
    "page_num": 0,
    "page_size": 0,
    "start_time": 1719214578292,
    "task_ids": [
      {}
    ]
  },
  "path": {
    "service_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListLinesUsing --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  list.[N].detail.[N].date
    integer    统计时间
  list.[N].detail.[N].pass_rate
    number    成功率
  list.[N].detail.[N].task_id
    string    任务id
  list.[N].detail.[N].task_name
    string    任务名称
  list.[N].task_id
    string    任务id
  list.[N].task_name
    string    任务名称
  page_num
    integer    页码
  page_size
    integer    分页大小
  total_page
    integer    总页数
  total_size
    integer    总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "list": [
    {
      "detail": [
        {
          "date": 0,
          "pass_rate": 0,
          "task_id": "string",
          "task_name": "string"
        }
      ],
      "task_id": "string",
      "task_name": "string"
    }
  ],
  "page_num": 1,
  "page_size": 10,
  "total_page": 1,
  "total_size": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
