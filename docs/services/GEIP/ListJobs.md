# ListJobs

查询Job列表

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/geip/jobs`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  --action
    optional    array    query    根据action过滤
  --fields
    optional    array    query    - 功能说明：展示字段
    - 约束：若选择了展示字段，则响应体只会返回选中的字段返回
  --id
    optional    array    query    根据资源ID过滤
  --limit
    optional    integer    query    每页条数
  --marker
    optional    string    query    分页起始点
  --offset
    optional    integer    query    分页起始点
  --page_reverse
    optional    boolean    query    翻页方向
  --sort_dir
    optional    array    query    排序的方向，倒序或者正序
  --sort_key
    optional    array    query    按照sort_key指定的字段排序
  --status
    optional    array    query    根据job状态过滤
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP ListJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "action": [
      "value1"
    ],
    "fields": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "page_reverse": true,
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "value1"
    ],
    "status": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP ListJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  jobs.[N].id
    string    Job的ID
  jobs.[N].action
    string    处理规则
  jobs.[N].status
    string    状态
  jobs.[N].error_task
    string    error_task
  jobs.[N].error_code
    string    error_code
  jobs.[N].error_message
    string    error_message
  jobs.[N].start_time
    string    起始时间
  jobs.[N].end_time
    string    结束时间
  page_info.next_marker
    string    翻页时，作为后一页的marker取值
  page_info.previous_marker
    string    翻页时，作为前一页的marker取值
  page_info.current_count
    integer    当前页的数据总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "action": "CreateGEIPGraph",
      "end_time": "2023-12-12T07:37:36Z",
      "error_code": null,
      "error_message": null,
      "error_task": null,
      "id": "1318b3c3-75a1-46e7-845f-0562d07de7e0",
      "start_time": "2023-12-12T07:37:36Z",
      "status": "FINISH_SUCC"
    },
    {
      "action": "CreateGEIPGraph",
      "end_time": "2023-12-12T07:34:44Z",
      "error_code": null,
      "error_message": null,
      "error_task": null,
      "id": "1cb1a0a8-3647-43a1-9b0c-1105539f35d2",
      "start_time": "2023-12-12T07:34:44Z",
      "status": "FINISH_SUCC"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "1318b3c3-75a1-46e7-845f-0562d07de7e0"
  },
  "request_id": "ce9c7dfb77ee01f7987a86030650be4f"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
