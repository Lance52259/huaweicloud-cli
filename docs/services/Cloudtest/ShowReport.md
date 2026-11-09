# ShowReport

实时计算单个自定义报表

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v4/{{project_id}}/versions/{{plan_id}}/custom-reports/generate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --plan_id
    required    string    path    分支/计划id
  --analysis_dim_row
    optional    string    body    分析维度。该参数选择横坐标（X轴）维度，不传会返回空列表。
  --compare_dim_column
    optional    string    body    对比维度
  --filter.creatorIds
    optional    string    body    创建人
  --filter.endTime
    optional    string    body    结束时间
  --filter.isAssociateIssue
    optional    string    body    是否关联需求
  --filter.labelIds
    optional    string    body    标签
  --filter.moduleIds
    optional    string    body    级别
  --filter.ownerIds
    optional    string    body    所属人
  --filter.ranks
    optional    string    body    级别
  --filter.releaseIds
    optional    string    body    releaseId
  --filter.results
    optional    string    body    结果
  --filter.startTime
    optional    string    body    开始时间
  --filter.status
    optional    string    body    状态
  --name
    optional    string    body    报表名称
  --workpiece_type
    optional    string    body    工件类型(用例：case,测试套：suite)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowReport --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowReport --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "analysis_dim_row": "string",
    "compare_dim_column": "string",
    "filter": {
      "creatorIds": "1445148",
      "endTime": "2020-09-08 10:42:07",
      "isAssociateIssue": "true",
      "labelIds": "1",
      "moduleIds": "1",
      "ownerIds": "1445148",
      "ranks": "1",
      "releaseIds": "1",
      "results": "1",
      "startTime": "2020-09-08 10:42:07",
      "status": "1"
    },
    "name": "string",
    "workpiece_type": "string"
  },
  "path": {
    "plan_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ShowReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    success|error
  result.total
    integer    起始记录数大于实际总条数时，值为0，分页请求才有此值
  result.value.id
    string    报表id
  result.value.name
    string    报表名称
  result.value.filter.creatorIds
    string    创建人
  result.value.filter.ownerIds
    string    所属人
  result.value.filter.ranks
    string    级别
  result.value.filter.releaseIds
    string    releaseId
  result.value.filter.status
    string    状态
  result.value.filter.moduleIds
    string    级别
  result.value.filter.results
    string    结果
  result.value.filter.labelIds
    string    标签
  result.value.filter.startTime
    string    开始时间
  result.value.filter.endTime
    string    结束时间
  result.value.filter.isAssociateIssue
    string    是否关联需求
  result.value.workpiece_type
    string    工件类型(用例：case,测试套：task)
  result.value.analysis_dimension
    string    分析维度
  result.value.compare_dimension
    string    对比维度
  result.value.chart_data.[N].id
    string    报表id
  result.value.chart_data.[N].name
    string    报表名称
  result.value.chart_data.[N].analyze_dim.id
    string    id
  result.value.chart_data.[N].analyze_dim.name
    string    名称
  result.value.chart_data.[N].analyze_dim.value
    integer    值
  result.value.chart_data.[N].compare_dim.[N].id
    string    id
  result.value.chart_data.[N].compare_dim.[N].name
    string    名称
  result.value.chart_data.[N].compare_dim.[N].value
    integer    值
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
      "analysis_dimension": "AUTHOR",
      "chart_data": [
        {
          "analyze_dim": {
            "id": "1",
            "name": "名称",
            "value": 0
          },
          "compare_dim": [
            {
              "id": "1",
              "name": "名称",
              "value": 0
            }
          ],
          "id": "1",
          "name": "报表名称"
        }
      ],
      "compare_dimension": "AUTHOR",
      "filter": {
        "creatorIds": "1445148",
        "endTime": "2020-09-08 10:42:07",
        "isAssociateIssue": "true",
        "labelIds": "1",
        "moduleIds": "1",
        "ownerIds": "1445148",
        "ranks": "1",
        "releaseIds": "1",
        "results": "1",
        "startTime": "2020-09-08 10:42:07",
        "status": "1"
      },
      "id": "1",
      "name": "报表名称",
      "workpiece_type": "case"
    }
  },
  "status": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
