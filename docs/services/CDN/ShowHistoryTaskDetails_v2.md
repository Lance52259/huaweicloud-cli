# ShowHistoryTaskDetails

查询刷新预热任务详情。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/historytasks/{{history_tasks_id}}/detail`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --history_tasks_id
    required    string    path    刷新任务ID。
  --create_time
    optional    integer    query    刷新预热任务的创建时间。不传参默认为查询7天内的任务。最长可查询15天内数据。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示查询资源所属项目，"all"表示所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --page_number
    optional    integer    query    刷新预热的urls当前查询为第几页，取值范围为1-65535。默认值1。
  --page_size
    optional    integer    query    刷新预热的urls所显示单页最大数量，取值范围为1-10000。page_size和page_number必须同时传值。默认值30。
  --status
    optional    string    query    url的状态 processing 处理中，succeed 完成，failed 失败，waiting 等待，refreshing 刷新中，preheating 预热中。
  --url
    optional    string    query    url的地址。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN ShowHistoryTaskDetails/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowHistoryTaskDetails/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "history_tasks_id": "value"
  },
  "query": {
    "create_time": 1,
    "enterprise_project_id": "value",
    "page_number": 1,
    "page_size": 1,
    "status": "value",
    "url": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN ShowHistoryTaskDetails/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    任务id。
  task_type
    string    任务类型，refresh：刷新任务；preheating：预热任务。
  status
    string    任务执行结果,task_done:成功，task_inprocess:处理中。
  urls.[N].id
    string    url的id
  urls.[N].url
    string    url的地址。
  urls.[N].status
    string    url的状态 processing 处理中，succeed 完成，failed 失败，waiting 等待，refreshing 刷新中，preheating 预热中。
  urls.[N].create_time
    integer    url创建时间，相对于UTC 1970-01-01到当前时间相隔的毫秒数。
  urls.[N].task_id
    string    任务id。
  urls.[N].task_type
    string    任务的类型， 其值可以为REFRESH：刷新任务、PREHEATING：预热任务、REFRESH_AFTER_PREHEATING：预热后刷新
  urls.[N].fail_classify
    string    失败原因，url状态为failed时返回。
      - ORIGIN_ERROR：源站错误。
      - INNER_ERROR：内部错误。
      - UNKNOWN_ERROR：未知错误。
  urls.[N].fail_desc
    string    刷新预热失败描述。
  create_time
    integer    创建时间。
  processing
    integer    处理中的url个数。
  succeed
    integer    成功处理的url个数。
  failed
    integer    处理失败的url个数。
  total
    integer    历史任务的url个数。
  file_type
    string    文件类型，file：文件；directory：目录，默认是文件file。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1532867923942,
  "failed": 0,
  "file_type": "file",
  "id": "ff80808xxxxxxxxx64797",
  "processing": 2,
  "status": "task_inprocess",
  "succeed": 0,
  "task_type": "preheating",
  "total": 2,
  "urls": [
    {
      "create_time": 1532867923942,
      "id": "ff80808264exxxxxxxxx60c4fe74798",
      "status": "processing",
      "task_id": "ff80808xxxxxxxxx64797",
      "task_type": "PREHEATING",
      "url": "http://www.example1.example2.com/index.html"
    },
    {
      "create_time": 1532867923942,
      "id": "ff80808*******************4799",
      "status": "processing",
      "task_id": "ff80808xxxxxxxxx64797",
      "task_type": "PREHEATING",
      "url": "http://www.example1.example2.com/web"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
