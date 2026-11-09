# UpdateIterator

修改测试计划

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`PUT /GT3KServer/v4/iterators/{{iterator_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --iterator_id
    required    string    path    迭代uri
  --name
    required    string    body    名称
  --project_uuid
    required    string    body    项目ID（云龙场景，传入微服务ID）
  --asyn_git
    optional    string    body    是否同步git库
  --current_stage
    optional    string    body    当前所处阶段
  --description
    optional    string    body    描述
  --is_master
    optional    string    body    是否为Master分支
  --is_update_risk
    optional    string    body    编辑风险信息标记
  --issue_list.[N].has_child
    optional    boolean    body    是否有子需求
  --issue_list.[N].is_open
    optional    boolean    body    是否展开
  --issue_list.[N].work_item_id
    optional    string    body    工作项编号
  --iterations.[N]
    optional    array<string>    body    关联迭代
  --number
    optional    string    body    开发分支名称
  --owner
    optional    string    body    处理者ID
  --pbi_id
    optional    string    body    PBI ID
  --pbi_name
    optional    string    body    PBI信息
  --pi_id
    optional    string    body    pi的id，层级关系：pi -> 迭代 -> 需求
  --plan_end_date
    optional    string    body    结束时间
  --plan_end_timestamp
    optional    integer    body    结束时间戳
  --plan_start_date
    optional    string    body    开始时间
  --plan_start_timestamp
    optional    integer    body    开始时间戳
  --project_name
    optional    string    body    项目名称（云龙场景，传入微服务名）
  --risk_des
    optional    string    body    风险描述
  --risk_rating
    optional    integer    body    风险等级
  --service_types.[N]
    optional    array<string>    body    测试类型
  --version
    optional    string    body    待测版本
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest UpdateIterator --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest UpdateIterator --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "asyn_git": "0",
    "current_stage": "create",
    "description": "这是描述",
    "is_master": "0",
    "is_update_risk": "1",
    "issue_list": [
      {
        "has_child": false,
        "is_open": false,
        "work_item_id": "2356888"
      }
    ],
    "iterations": [
      {}
    ],
    "name": "名称",
    "number": "开发分支名称",
    "owner": "efdb403066474ab08836b9eeaaa23bca",
    "pbi_id": "23381614",
    "pbi_name": "{\"pbiName\":\"HUTAF TMSS V600R013C00\",\"pbiPath\":[]}",
    "pi_id": "883309798865547265",
    "plan_end_date": "2021-01-01 00:00:00",
    "plan_end_timestamp": 1660617261016,
    "plan_start_date": "2021-01-01 00:00:00",
    "plan_start_timestamp": 1660617231016,
    "project_name": "CloudTMSSTest",
    "project_uuid": "1f22e3511dd348e38131b4066afbd0b4",
    "risk_des": "存在风险",
    "risk_rating": 0,
    "service_types": [
      {}
    ],
    "version": "1.0.0"
  },
  "path": {
    "iterator_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest UpdateIterator --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.uri
    string    资源URI
  result.value.type
    string    资源类型
  result.value.author
    string    创建人
  result.value.name
    string    名称
  result.value.rank
    integer    级别
  result.value.version
    string    待测版本
  result.value.owner
    string    处理者ID
  result.value.creator
    string    创建人ID
  result.value.iterations
    string    关联迭代
  result.value.description
    string    描述
  result.value.region
    string    区域
  result.value.last_modifier
    string    最后修改人
  result.value.last_modified
    string    最后修改时间
  result.value.last_modified_timestamp
    integer    修改时间时间戳
  result.value.last_change_time
    string    最后变更时间
  result.value.version_uri
    string    版本URI
  result.value.origin_uri
    string    源资源URI
  result.value.parent_uri
    string    父资源URI
  result.value.parent_path
    string    父资源路径
  result.value.creation_version_uri
    string    创建版本URI
  result.value.creation_date
    string    创建时间
  result.value.creation_date_timestamp
    integer    创建时间时间戳
  result.value.author_name
    string    创建人名称
  result.value.comment
    string    备注
  result.value.number
    string    编号
  result.value.is_master
    integer    是否为Master分支
  result.value.is_iterator
    integer    是否为迭代
  result.value.plan_start_date
    string    开始时间
  result.value.plan_end_date
    string    结束时间
  result.value.service_id
    string    微服务ID
  result.value.service_name
    string    微服务名
  result.value.pbi_id
    string    PBI ID
  result.value.pbi_name
    string    PBI信息
  result.value.plan_id
    string    计划ID
  result.value.metric_pbi_ids
    string    度量PBI ID
  result.value.metric_pbi_id_names
    string    度量PBI名称
  result.value.last_syn_date
    string    最后同步时间
  result.value.is_closed
    string    版本是否关闭
  result.value.asyn_git
    string    是否同步git库
  result.value.schema_no
    integer    schema编号
  result.value.finish_date
    string    迭代实际完成时间
  result.value.owner_name
    string    处理者名称
  result.value.creator_name
    string    创建人名称
  result.value.current_stage
    string    当前所处阶段
  result.value.service_types
    string    服务类型
  result.value.risk_rating
    integer    风险等级
  result.value.risk_des
    string    风险描述
  result.value.project_uuid
    string    项目ID
  result.value.domain_id
    string    租户ID
  result.value.pi_id
    string    pi的id
  result.reason
    string    业务失败的提示内容，对内接口才有此值
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.has_more
    boolean    -
  error.code
    string    业务失败的错误码
  error.reason
    string    业务失败的提示内容
  request_id
    string    由接口调用方传入，建议使用UUID保证请求的唯一性。
  server_address
    string    对内接口才有此属性
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": {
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
  },
  "server_address": "string",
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
