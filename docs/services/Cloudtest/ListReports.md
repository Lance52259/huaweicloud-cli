# ListReports

页面报表展示

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /testreport/v4/{{project_id}}/versions/{{version_id}}/custom-reports`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --version_id
    required    string    path    版本id
  --offset
    required    integer    query    页数，page_no大于等于1
  --page_size
    required    integer    query    每页显示的条目数量,最大支持200条
  --type
    required    integer    query    报表类型 1：首页用例库， 2：质量报告
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListReports --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListReports --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value",
    "version_id": "value"
  },
  "query": {
    "offset": 1,
    "page_size": 1,
    "type": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListReports --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.[N].id
    string    报表id
  result.value.[N].name
    string    报表名称
  result.value.[N].filter.creatorIds
    string    创建人
  result.value.[N].filter.ownerIds
    string    所属人
  result.value.[N].filter.ranks
    string    级别
  result.value.[N].filter.releaseIds
    string    releaseId
  result.value.[N].filter.status
    string    状态
  result.value.[N].filter.moduleIds
    string    级别
  result.value.[N].filter.results
    string    结果
  result.value.[N].filter.labelIds
    string    标签
  result.value.[N].filter.startTime
    string    开始时间
  result.value.[N].filter.endTime
    string    结束时间
  result.value.[N].filter.isAssociateIssue
    string    是否关联需求
  result.value.[N].workpiece_type
    string    工件类型(用例：case,测试套：task)
  result.value.[N].analysis_dimension
    string    分析维度
  result.value.[N].compare_dimension
    string    对比维度
  result.value.[N].chart_data.[N].id
    string    报表id
  result.value.[N].chart_data.[N].name
    string    报表名称
  result.value.[N].chart_data.[N].analyze_dim.id
    string    id
  result.value.[N].chart_data.[N].analyze_dim.name
    string    名称
  result.value.[N].chart_data.[N].analyze_dim.value
    integer    值
  result.value.[N].chart_data.[N].compare_dim.[N].id
    string    id
  result.value.[N].chart_data.[N].compare_dim.[N].name
    string    名称
  result.value.[N].chart_data.[N].compare_dim.[N].value
    integer    值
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
