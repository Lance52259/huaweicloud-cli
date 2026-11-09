# ListAllBranches

获取分支列表

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /GT3KServer/v4/branches`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_uuid
    required    string    query    项目ID（云龙场景，传入微服务ID）
  --sort_field
    optional    string    query    排序字段
  --sort_type
    optional    string    query    排序方式
```

## 请求示例

```bash
hcloud Cloudtest ListAllBranches --cli-profile=profileName --project_uuid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error;
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.[N].uri
    string    资源URI
  result.value.[N].type
    string    资源类型
  result.value.[N].author
    string    创建人
  result.value.[N].name
    string    名称
  result.value.[N].rank
    integer    级别
  result.value.[N].version
    string    待测版本
  result.value.[N].owner
    string    处理者ID
  result.value.[N].creator
    string    创建人ID
  result.value.[N].iterations
    string    关联迭代
  result.value.[N].description
    string    描述
  result.value.[N].region
    string    区域
  result.value.[N].last_modifier
    string    最后修改人
  result.value.[N].last_modified
    string    最后修改时间
  result.value.[N].last_modified_timestamp
    integer    修改时间时间戳
  result.value.[N].last_change_time
    string    最后变更时间
  result.value.[N].version_uri
    string    版本URI
  result.value.[N].origin_uri
    string    源资源URI
  result.value.[N].parent_uri
    string    父资源URI
  result.value.[N].parent_path
    string    父资源路径
  result.value.[N].creation_version_uri
    string    创建版本URI
  result.value.[N].creation_date
    string    创建时间
  result.value.[N].creation_date_timestamp
    integer    创建时间时间戳
  result.value.[N].author_name
    string    创建人名称
  result.value.[N].comment
    string    备注
  result.value.[N].number
    string    编号
  result.value.[N].is_master
    integer    是否为Master分支
  result.value.[N].is_iterator
    integer    是否为迭代
  result.value.[N].plan_start_date
    string    开始时间
  result.value.[N].plan_end_date
    string    结束时间
  result.value.[N].service_id
    string    微服务ID
  result.value.[N].service_name
    string    微服务名
  result.value.[N].pbi_id
    string    PBI ID
  result.value.[N].pbi_name
    string    PBI信息
  result.value.[N].plan_id
    string    计划ID
  result.value.[N].metric_pbi_ids
    string    度量PBI ID
  result.value.[N].metric_pbi_id_names
    string    度量PBI名称
  result.value.[N].last_syn_date
    string    最后同步时间
  result.value.[N].is_closed
    string    版本是否关闭
  result.value.[N].asyn_git
    string    是否同步git库
  result.value.[N].schema_no
    integer    schema编号
  result.value.[N].finish_date
    string    迭代实际完成时间
  result.value.[N].owner_name
    string    处理者名称
  result.value.[N].creator_name
    string    创建人名称
  result.value.[N].current_stage
    string    当前所处阶段
  result.value.[N].service_types
    string    服务类型
  result.value.[N].risk_rating
    integer    风险等级
  result.value.[N].risk_des
    string    风险描述
  result.value.[N].project_uuid
    string    项目ID
  result.value.[N].domain_id
    string    租户ID
  result.value.[N].pi_id
    string    pi的id
  result.reason
    string    业务失败的提示内容，对内接口才有此值
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.has_more
    boolean    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": [
      {
        "asyn_git": "0",
        "author": "efdb403066474ab08836b9eeaaa23bca",
        "author_name": "tester",
        "comment": "备注",
        "creation_date": "string",
        "creation_date_timestamp": 1660617231016,
        "creation_version_uri": "001s16gt68e",
        "creator": "efdb403066474ab08836b9eeaaa23bca",
        "creator_name": "张三",
        "current_stage": "create",
        "description": "这是描述",
        "domain_id": "077825a74480d4cc0f4ac01fd3fad800",
        "finish_date": "string",
        "is_closed": "0",
        "is_iterator": 0,
        "is_master": 0,
        "iterations": "[\"12574997\"]",
        "last_change_time": "string",
        "last_modified": "string",
        "last_modified_timestamp": 1660617231016,
        "last_modifier": "efdb403066474ab08836b9eeaaa23bca",
        "last_syn_date": "string",
        "metric_pbi_id_names": "[{\"pbiName\":{\"pbiName\":\"HUTAF TMSS V600R013C00\",\"pbiPath\":[{\"catagary\":\"402-00024751\",\"id\":\"23381614\"}]},\"pbiId\":\"23381614\"}]",
        "metric_pbi_ids": "7075714;",
        "name": "名称",
        "number": "编号",
        "origin_uri": "001rv5i9u14",
        "owner": "efdb403066474ab08836b9eeaaa23bca",
        "owner_name": "处理者名称",
        "parent_path": "/b6c4288728234a2e804b6df9465d7b5b/001s16gt68e",
        "parent_uri": "001s16gt68e",
        "pbi_id": "23381614",
        "pbi_name": "{\"pbiName\":\"HUTAF TMSS V600R013C00\",\"pbiPath\":[]}",
        "pi_id": "1",
        "plan_end_date": "string",
        "plan_id": "16086987a0274cf98acd255c3029d589",
        "plan_start_date": "string",
        "project_uuid": "1f22e3511dd348e38131b4066afbd0b4",
        "rank": 1,
        "region": "cn-north-7",
        "risk_des": "存在风险",
        "risk_rating": 0,
        "schema_no": 12,
        "service_id": "73ad9ecbf32f44928b51a5d2c96720b8",
        "service_name": "CloudTMSSTest",
        "service_types": "[\"0\",\"1\",\"6\"]",
        "type": "TestVersion",
        "uri": "001s16gt6q5",
        "version": "1.0.0",
        "version_uri": "001s16gt68e"
      }
    ]
  },
  "status": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "string",
  "reason": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
