# ShowHistoryTaskDetails

查询刷新预热任务详情。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/historytasks/{{history_tasks_id}}/detail`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CDN ShowHistoryTaskDetails/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowHistoryTaskDetails/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud CDN ShowHistoryTaskDetails/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
