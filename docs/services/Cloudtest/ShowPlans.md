# ShowPlans

项目下查询测试计划列表

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/projects/{{project_id}}/plans`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页显示的条目数量，取值范围为1-200
  --offset
    required    integer    query    页号，取值范围为1-20000
  --current_stage
    optional    string    query    测试计划所处阶段（create,design,execute,report）
  --name
    optional    string    query    模糊查询使用(针对测试计划名称)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowPlans --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowPlans --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "current_stage": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ShowPlans --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  [N].plan_id
    string    测试计划id
  [N].name
    string    测试计划名称
  [N].start_date
    string    测试计划开始时间
  [N].end_date
    string    测试计划截止时间
  [N].finish_date
    string    测试计划实际完成时间（测试计划实际完成指测试计划下所有测试用例处于完成状态）
  [N].project_id
    string    项目id
  [N].current_stage
    string    当前测试计划所处的阶段
  [N].expire_day
    integer    获取超期时间,正值表示已超期
  [N].creator.id
    string    测试计划创建者id
  [N].creator.nick_name
    string    测试计划创建者的昵称，当用户未设置昵称时不返回该字段
  [N].creator.user_name
    string    测试计划创建者的用户名称
  [N].owner.id
    string    测试计划处理者id
  [N].owner.name
    string    测试计划处理者名称，优先返回nickName，不存在则返回userName
  [N].owner.nick_name
    string    测试计划处理者的昵称，当用户未设置昵称时不返回该字段
  [N].owner.user_name
    string    测试计划处理者的用户名称
  [N].design_stage.case_count
    integer    用例个数
  [N].design_stage.issue_count
    integer    需求个数
  [N].design_stage.issue_covered_count
    string    已被用例关联的需求个数
  [N].execute_stage.defect_count
    integer    缺陷个数
  [N].execute_stage.completed_defect_count
    integer    已完成缺陷个数
  [N].execute_stage.case_pass_rate
    string    用例通过率,按用例结果计算
  [N].execute_stage.executed_case_count
    integer    已执行用例数, 按用例状态统计
  [N].report_stage.case_complete_rate
    string    用例完成率,按状态统计
  [N].iteration.id
    string    对象编号
  [N].iteration.name
    string    对象名称
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
[
  {
    "current_stage": "design",
    "design_stage": {
      "case_count": 2,
      "issue_count": 0,
      "issue_covered_count": 0
    },
    "end_date": "2021-07-10",
    "execute_stage": {
      "case_pass_rate": "0.00%",
      "completed_defect_count": 0,
      "defect_count": 0,
      "executed_case_count": 0
    },
    "expire_day": -4,
    "finish_date": "2021-07-10",
    "iteration": {
      "id": "24980197",
      "name": "迭代1"
    },
    "name": "测试",
    "owner": {
      "id": "efdb403066474ab08836b9eeaaa23bca",
      "name": "测试Tester"
    },
    "plan_id": "c7c2ddf2ea914164ac6ee76bf11a30ea",
    "project_uuid": "9b26f58ec29943f681804a6628779a23",
    "report_stage": {
      "case_complete_rate": "100.00%"
    },
    "start_date": "2021-07-10"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
