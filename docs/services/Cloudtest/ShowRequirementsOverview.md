# ShowRequirementsOverview

质量报告需求测试情况统计

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /testreport/v4/{{project_id}}/versions/{{version_id}}/requirements/overview`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --version_id
    required    string    path    版本id
  --fixed_version_id
    optional    string    body    筛选迭代ID
  --key_word
    optional    string    body    关键字
  --module_id
    optional    string    body    模块ID
  --page_no
    optional    integer    body    页码
  --page_size
    optional    integer    body    每页数量
  --pi_filter.all_pi
    optional    boolean    body    pi下拉框全选标识，全选时为true
  --pi_filter.pi_sprints.[N].pi_id
    optional    string    body    pi的id，层级关系：pi -> 迭代 -> 需求
  --pi_filter.pi_sprints.[N].sprints.[N]
    optional    array<string>    body    迭代列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ShowRequirementsOverview --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ShowRequirementsOverview --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "fixed_version_id": "0001719bab7a4b1fba9bc2631ad1fe7b,0000b05bc97c47b1a84ad18106ee7b3c",
    "key_word": "关键字",
    "module_id": "60ace553eaf7c955f8cf1615",
    "page_no": 1,
    "page_size": 15,
    "pi_filter": {
      "all_pi": true,
      "pi_sprints": [
        {
          "pi_id": "883309798865547265",
          "sprints": [
            {}
          ]
        }
      ]
    }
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
hcloud Cloudtest ShowRequirementsOverview --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    success|error;
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.total_number
    integer    质量报告需求测试情况总数
  result.value.requirement_overview_list.[N].name
    string    需求名称
  result.value.requirement_overview_list.[N].workitem_id
    string    需求id
  result.value.requirement_overview_list.[N].sequence_id
    string    需求序列编号
  result.value.requirement_overview_list.[N].board_id
    string    看板需求id
  result.value.requirement_overview_list.[N].tracker_id
    string    需求类型id
  result.value.requirement_overview_list.[N].tracker_name
    string    需求类型
  result.value.requirement_overview_list.[N].relate_case_number
    integer    需求关联用例总数
  result.value.requirement_overview_list.[N].case_pass_vo.pass_rate
    string    需求关联用例通过率
  result.value.requirement_overview_list.[N].case_pass_vo.result_number_list.[N].name
    string    名称
  result.value.requirement_overview_list.[N].case_pass_vo.result_number_list.[N].value
    integer    值
  result.value.requirement_overview_list.[N].case_execute_vo.execute_rate
    string    需求关联用例执行率
  result.value.requirement_overview_list.[N].case_execute_vo.executed_number
    integer    需求关联已执行用例总数
  result.value.requirement_overview_list.[N].case_execute_vo.not_executed_number
    integer    需求关联未执行用例总数
  result.value.requirement_overview_list.[N].relate_defect_number
    integer    需求关联缺陷总数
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "result": {
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": {
      "requirement_overview_list": [
        {
          "board_id": "4082e17c171140168645a766cec1ed32",
          "case_execute_vo": {
            "execute_rate": "12.3%",
            "executed_number": 10,
            "not_executed_number": 5
          },
          "case_pass_vo": {
            "pass_rate": "12.3%",
            "result_number_list": [
              {
                "name": "新建",
                "value": 22
              }
            ]
          },
          "name": "epic1",
          "relate_case_number": 2,
          "relate_defect_number": 5,
          "sequence_id": "AR20221203705265",
          "tracker_id": "1",
          "tracker_name": "需求",
          "workitem_id": "6029451"
        }
      ],
      "total_number": 100
    }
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
