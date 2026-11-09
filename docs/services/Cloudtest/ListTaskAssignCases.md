# ListTaskAssignCases

获取测试套关联用例详情

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /GT3KServer/v4/{{project_id}}/tasks/{{task_id}}/testcases/batch-query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务uri
  --associated_issue
    optional    boolean    body    是否关联需求（null：不限，false：未关联，true：已关联）
  --feature_uri
    optional    string    body    特性目录URI
  --is_available
    optional    boolean    body    用例是否可用
  --is_script_exist
    optional    boolean    body    用例脚本字段是否有值
  --issue_id
    optional    string    body    需求id
  --key_word
    optional    string    body    关键字
  --owners.[N]
    optional    array<string>    body    处理人过滤数组
  --page_no
    optional    integer    body    页码
  --page_size
    optional    integer    body    页数量
  --rank_ids.[N]
    optional    array<integer>    body    用例等级ID集合
  --release_dev
    optional    string    body    任务版本过滤条件，影响关联任务的结果查询，查询当前任务版本下的用例最新结果
  --results.[N]
    optional    array<string>    body    结果过滤
  --select_all_pages
    optional    boolean    body    是否全选所有页（null：不全选，false：不全选，true：全选），用于任务批量执行结果功能，只返回用例uri，不返回其他信息
  --sort_field
    optional    string    body    排序字段
  --sort_type
    optional    string    body    排序方法
  --stage
    optional    integer    body    测试用例在任务中的阶段
  --status.[N]
    optional    array<string>    body    状态过滤
  --task_result_uri
    optional    string    body    测试套结果uri
  --version_uri
    optional    string    body    分支/迭代uri
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListTaskAssignCases --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListTaskAssignCases --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "associated_issue": true,
    "feature_uri": "004s6kfel2q",
    "is_available": true,
    "is_script_exist": true,
    "issue_id": "需求id",
    "key_word": "名称/编号",
    "owners": [
      {}
    ],
    "page_no": 1,
    "page_size": 15,
    "rank_ids": [
      {}
    ],
    "release_dev": "1",
    "results": [
      {}
    ],
    "select_all_pages": true,
    "sort_field": "creationDate",
    "sort_type": "DESC",
    "stage": 1,
    "status": [
      {}
    ],
    "task_result_uri": "004s6kfel2q",
    "version_uri": "912312pbu6aaf"
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListTaskAssignCases --cli-profile=profileName --cli-jsonInput=request.json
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
    string    关联关系uri
  result.value.[N].sort
    integer    排序顺序
  result.value.[N].owner
    string    责任人id
  result.value.[N].stage
    integer    测试阶段
  result.value.[N].project_uuid
    string    项目id
  result.value.[N].task_uri
    string    任务uri
  result.value.[N].update_time
    string    更新时间
  result.value.[N].updator_name
    string    更新人
  result.value.[N].updator
    string    更新人id
  result.value.[N].case_uri
    string    用例uri
  result.value.[N].is_available
    integer    是否可用
  result.value.[N].test_case_name
    string    用例名称
  result.value.[N].feature_uri
    string    用例目录Uri
  result.value.[N].test_case_number
    string    用例编号
  result.value.[N].svn_script_path
    string    脚本路径
  result.value.[N].status_code
    string    状态
  result.value.[N].status_name
    string    状态名称
  result.value.[N].result_code
    string    结果id
  result.value.[N].result_name
    string    结果名称
  result.value.[N].owner_name
    string    责任人名称
  result.value.[N].execute_latest_time
    string    最新执行时间
  result.value.[N].execute_duration
    string    执行时长
  result.value.[N].is_keyword
    integer    是否是关键用例
  result.value.[N].net_work_script_name
    string    脚本名称
  result.value.[N].rank_id
    integer    用例等级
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
        "case_uri": "89kjdkfikddkuvy",
        "execute_duration": "100",
        "execute_latest_time": "string",
        "feature_uri": "89kjdkfikddkuvy",
        "is_available": 1,
        "is_keyword": 1,
        "net_work_script_name": "脚本名称01",
        "owner": "j90k05576nb2e",
        "owner_name": "用户名称01",
        "project_uuid": "kju8b8990bde515fmj0kg4",
        "rank_id": 2,
        "result_code": "j90k05576nb2e",
        "result_name": "结果",
        "sort": 1,
        "stage": 1,
        "status_code": "状态",
        "status_name": "8uh576nb1412e",
        "svn_script_path": "脚本路径",
        "task_uri": "awd7j909kmaw00fmghi45j",
        "test_case_name": "名称01",
        "test_case_number": "编号01",
        "update_time": "string",
        "updator": "awd54dfgs78th6rig",
        "updator_name": "用户名称01",
        "uri": "kiun9511ljlkdsuyd"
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
