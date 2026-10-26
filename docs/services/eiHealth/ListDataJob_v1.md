# ListDataJob

获取数据作业列表

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/data-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --creator
    optional    string    query    创建者名称
  --finish_from_time
    optional    integer    query    查询该时间之后完成的数据作业
  --finish_to_time
    optional    integer    query    查询该时间之前完成的数据作业
  --from_time
    optional    integer    query    查询该时间之后创建的数据作业
  --limit
    optional    integer    query    查询条数
  --name
    optional    string    query    数据作业名称
  --offset
    optional    integer    query    查询偏移量
  --sort_dir
    optional    string    query    排序规则 目前默认时间降序
  --sort_key
    optional    string    query    排序规则 目前默认时间降序，支持根据status,name,type,creator,create_time,end_time
  --status
    optional    string    query    数据作业状态
  --to_time
    optional    integer    query    查询该时间之前创建的数据作业
  --type
    optional    string    query    数据作业类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth ListDataJob/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ListDataJob/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  },
  "query": {
    "creator": "value",
    "finish_from_time": 1,
    "finish_to_time": 1,
    "from_time": 1,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "to_time": 1,
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth ListDataJob/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总条数
  data_jobs.[N].creator
    string    数据作业创建者
  data_jobs.[N].end_time
    string    数据作业结束时间
  data_jobs.[N].id
    string    数据作业ID
  data_jobs.[N].name
    string    数据作业名称
  data_jobs.[N].create_time
    string    数据作业创建时间
  data_jobs.[N].status
    string    数据作业状态
  data_jobs.[N].finish_count
    integer    数据作业完成数
  data_jobs.[N].total_count
    integer    数据作业总数
  data_jobs.[N].type
    string    数据作业类型
  data_jobs.[N].failed_reason
    string    数据作业失败原因
  data_jobs.[N].additions
    string    附加信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 30,
  "data_jobs": [
    {
      "create_time": "2021-04-21T09:30:37Z",
      "creator": "creator",
      "end_time": "2021-04-21T09:30:37Z",
      "finish_count": 4,
      "id": "94116a6b-1945-4581-b64c-2cea712988ab",
      "name": "DataDelete-20210421093037",
      "status": "SUCCEED",
      "total_count": 10,
      "type": "DELETE_DATA"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
