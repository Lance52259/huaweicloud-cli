# ShowAllFeatureChildren

获取目录\特性树

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /GT3KServer/v5/features/{{feature_id}}/children`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --feature_id
    required    string    path    -
  --activity
    optional    string    body    活动
  --contain_total
    optional    boolean    body    是否包含用例数
  --owner
    optional    string    body    责任人
  --page_number
    optional    integer    body    页码
  --page_size
    optional    integer    body    每页数量
  --project_uuid
    optional    string    body    项目id
  --service_type
    optional    string    body    用例服务类型
  --sort_type
    optional    string    body    排序类型
  --stage
    optional    string    body    阶段
  --task_uri
    optional    string    body    任务uri
  --version_uri
    optional    string    body    版本URI
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowAllFeatureChildren --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowAllFeatureChildren --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "activity": "1",
    "contain_total": true,
    "owner": "15a9eb8ee74a",
    "page_number": 1,
    "page_size": 10,
    "project_uuid": "true",
    "service_type": "1",
    "sort_type": "desc",
    "stage": "1",
    "task_uri": "15a9eb8ee74a",
    "version_uri": "15a9eb8ee74a"
  },
  "path": {
    "feature_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ShowAllFeatureChildren --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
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
  result.value.[N].owner
    string    责任人
  result.value.[N].frequence
    string    frequence值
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
  result.value.[N].is_feature
    string    是否特性
  result.value.[N].relate_htsm
    string    是否关联特性
  result.value.[N].aw_unique_id
    string    aw id
  result.value.[N].test_mind_id
    string    脑图id
  result.value.[N].test_mind_url
    string    脑图url
  result.value.[N].project_uuid
    string    项目id
  result.value.[N].case_total
    integer    用例总数
  result.value.[N].execd_total
    integer    执行总数
  result.value.[N].is_direct_relation
    boolean    is_direct_relation
  result.value.[N].has_child
    boolean    是否有子特性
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
    "value": [
      {
        "author": "efdb403066474ab08836b9eeaaa23bca",
        "author_name": "tester",
        "aw_unique_id": "0",
        "case_total": 1,
        "comment": "备注",
        "creation_date": "string",
        "creation_date_timestamp": 1660617231016,
        "creation_version_uri": "001s16gt68e",
        "execd_total": 1,
        "frequence": "fb567305-6c30-4fdc-aa51-b3cc83a96ceb",
        "has_child": true,
        "is_direct_relation": true,
        "is_feature": "1",
        "last_change_time": "string",
        "last_modified": "string",
        "last_modified_timestamp": 1660617231016,
        "last_modifier": "efdb403066474ab08836b9eeaaa23bca",
        "name": "名称",
        "number": "编号",
        "origin_uri": "001rv5i9u14",
        "owner": "责任人",
        "parent_path": "/b6c4288728234a2e804b6df9465d7b5b/001s16gt68e",
        "parent_uri": "001s16gt68e",
        "project_uuid": "7568jtfrc324e15a9eb8ee74a96a474",
        "rank": 1,
        "region": "cn-north-7",
        "relate_htsm": "0",
        "test_mind_id": "saw2aw7x4sjk",
        "test_mind_url": "7ws37623xf20",
        "type": "TestVersion",
        "uri": "001s16gt6q5",
        "version_uri": "001s16gt68e"
      }
    ]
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
