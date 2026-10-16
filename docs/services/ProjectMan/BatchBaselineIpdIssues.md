# BatchBaselineIpdIssues

需要批量基线IPD项目下的工作项时，可调用此接口。用户可以根据待基线的工作项ID数组对工作项进行批量基线。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v1/ipdprojectservice/projects/{{project_id}}/issues/batch-update`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --attribute.baseline
    required    string    body    工作项基线标识。
  --id.[N]
    required    array<string>    body    需要基线的工作项ID数组。可以通过查询工作项列表或者查询树状工作项接口获取，响应消息体中的id字段的值就是工作项ID。
```

## 请求示例

1. 执行 `hcloud ProjectMan BatchBaselineIpdIssues --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan BatchBaselineIpdIssues --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "attribute": {
      "baseline": "value"
    },
    "id": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan BatchBaselineIpdIssues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].success.[N].id
    string    变更的工作项ID。
  result.[N].success.[N].modified_by
    string    工作项变更人ID。
  result.[N].success.[N].baseline
    string    工作项基线结果。
  result.[N].success.[N].operation_id
    string    工作项基线的操作记录ID。
  result.[N].success.[N].modified_date
    string    工作项完成基线的unix时间戳，单位：毫秒。
  result.[N].success.[N].number
    string    基线的工作项编号。 基线失败时返回。
  result.[N].success.[N].title
    string    基线的工作项标题。 基线失败时返回。
  result.[N].success.[N].fail_message
    string    工作项基线失败原因。 基线失败时返回。
  result.[N].failed.[N].id
    string    变更的工作项ID。
  result.[N].failed.[N].modified_by
    string    工作项变更人ID。
  result.[N].failed.[N].baseline
    string    工作项基线结果。
  result.[N].failed.[N].operation_id
    string    工作项基线的操作记录ID。
  result.[N].failed.[N].modified_date
    string    工作项完成基线的unix时间戳，单位：毫秒。
  result.[N].failed.[N].number
    string    基线的工作项编号。 基线失败时返回。
  result.[N].failed.[N].title
    string    基线的工作项标题。 基线失败时返回。
  result.[N].failed.[N].fail_message
    string    工作项基线失败原因。 基线失败时返回。
  result.[N].success_num
    integer    成功数量。
  result.[N].fail_num
    integer    失败数量。
  status
    string    返回状态。
  message
    string    操作失败原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "",
  "result": [
    {
      "fail_num": 1,
      "failed": [
        {
          "fail_message": "工作项正在基线评审中，请先完成评审",
          "id": "1241755389964099584",
          "number": "IR20260320396627",
          "title": "IR-批量基线01"
        }
      ],
      "success": [
        {
          "baseline": "baselined",
          "id": "1241755327536074752",
          "modified_by": "c533da3e53244b589e7175bb766859ac",
          "modified_date": "1774431523578",
          "operation_id": "9921e464-82c0-44a5-98d7-f76be9f5ca54"
        }
      ],
      "success_num": 1
    }
  ],
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.02176813",
  "error_msg": "当前用户无操作权限"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
