# ListIssueTree

查询需求树

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /GT3KServer/v4/{{project_id}}/versions/{{version_id}}/issue-tree`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --version_id
    required    string    path    版本id
  --filter.iteration_ids.[N]
    optional    array<string>    body    迭代id列表
  --filter.module_id
    optional    string    body    模块id
  --filter.pi_sprints.[N].pi_id
    optional    string    body    pi的id，层级关系：pi -> 迭代 -> 需求
  --filter.pi_sprints.[N].sprints.[N]
    optional    array<string>    body    迭代列表
  --filter.status_id
    optional    string    body    需求状态id
  --filter.subject
    optional    string    body    需求名
  --include_sub_issue
    optional    boolean    body    是否统计子需求的用例数，默认true
  --module_id
    optional    string    body    模块id
  --page_number
    optional    integer    body    页码
  --page_size
    optional    integer    body    每页数量
  --parent_id
    optional    string    body    父节点id
  --service_type
    optional    integer    body    服务类型
  --service_types.[N]
    optional    array<integer>    body    服务类型集合
  --task_uri
    optional    string    body    任务udi
  --tracker_id
    optional    string    body    trackerId
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListIssueTree --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListIssueTree --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "filter": {
      "iteration_ids": [
        {}
      ],
      "module_id": "84379534,4387123,4506456",
      "pi_sprints": [
        {
          "pi_id": "883309798865547265",
          "sprints": [
            {}
          ]
        }
      ],
      "status_id": "2,3",
      "subject": "13"
    },
    "include_sub_issue": false,
    "module_id": "1233",
    "page_number": 1,
    "page_size": 10,
    "parent_id": "12345",
    "service_type": 1,
    "service_types": [
      {}
    ],
    "task_uri": "12313",
    "tracker_id": "5,6,7"
  },
  "path": {
    "project_id": "value",
    "version_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListIssueTree --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
  result.value.[N].name
    string    工作项名称
  result.value.[N].owner
    string    处理人
  result.value.[N].path
    string    工作项路径
  result.value.[N].start_date
    string    预计开始日期
  result.value.[N].due_date
    string    预计结束日期
  result.value.[N].region
    string    逻辑region，外部使用公有云实际区域，内部使用默认值
  result.value.[N].creator
    string    创建人
  result.value.[N].updator
    string    更新人
  result.value.[N].project_uuid
    string    项目ID，外部使用项目ID，内部使用默认值
  result.value.[N].work_item_id
    string    工作项编号
  result.value.[N].status_id
    string    状态ID
  result.value.[N].status_name
    string    状态
  result.value.[N].tracker_id
    string    类型ID
  result.value.[N].tracker_name
    string    类型
  result.value.[N].iteration_id
    string    迭代ID
  result.value.[N].module_id
    string    模块ID
  result.value.[N].severity_id
    string    重要程度ID
  result.value.[N].severity_name
    string    重要程度
  result.value.[N].parent_workitem_id
    string    父工作项编号
  result.value.[N].board_id
    string    看板ID
  result.value.[N].board_name
    string    看板
  result.value.[N].create_time
    string    创建时间
  result.value.[N].update_time
    string    更新时间
  result.value.[N].iteration_name
    string    迭代名
  result.value.[N].module_name
    string    模块名
  result.value.[N].module_path
    string    模块path
  result.value.[N].module_path_name
    string    模块路径名称
  result.value.[N].owner_name
    string    处理人
  result.value.[N].have_child_dynamic
    boolean    父工作项下是否有子工作项包含动态
  result.value.[N].has_child
    boolean    父工作项下是否有子工作项
  result.value.[N].issue_dynamic_count
    integer    需求动态数量
  result.value.[N].case_count
    integer    用例数量
  result.value.[N].sequence_id
    string    xBoard项目工作项序列号
  result.value.[N].pi_id
    string    pi的id，层级关系：pi -> 迭代 -> 需求
  result.value.[N].pi_name
    string    迭代ID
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
    "value": [
      {
        "board_id": "ad0394a7a27842c281a345ec5d2a8f2c",
        "board_name": "需求",
        "case_count": 10,
        "create_time": "string",
        "creator": "efdb403066474ab08836b9eeaaa23bca",
        "due_date": "2020-12-15",
        "has_child": true,
        "have_child_dynamic": true,
        "issue_dynamic_count": 12,
        "iteration_id": "12233037",
        "iteration_name": "迭代1",
        "module_id": "167561",
        "module_name": "模块1",
        "module_path": "id1/id2",
        "module_path_name": "模块1/模块2",
        "name": "查找产品功能按钮无效",
        "owner": "e8ad9e7478c94f4eaf90d5a379af9cb1",
        "owner_name": "测试Tester",
        "parent_workitem_id": "1279405",
        "path": "1279401,1279405,1279421",
        "pi_id": "883309798865547265",
        "pi_name": "12233037",
        "project_uuid": "73ad9ecbf32f44928b51a5d2c96720b8",
        "region": "cn-north-7",
        "sequence_id": "5875482",
        "severity_id": "12",
        "severity_name": "一般",
        "start_date": "2020-11-30",
        "status_id": "1",
        "status_name": "新建",
        "tracker_id": "7",
        "tracker_name": "Story",
        "update_time": "string",
        "updator": "3c3bb8f0fab340489cc4563ded7ef63c",
        "work_item_id": "2356888"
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
