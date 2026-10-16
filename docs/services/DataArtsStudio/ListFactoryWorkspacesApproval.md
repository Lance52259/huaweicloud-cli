# ListFactoryWorkspacesApproval

查询审批中心列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/workspaces/approval`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --apply_id
    optional    string    query    申请单号。
  --approver_name
    optional    string    query    审批人。
  --begin_time
    optional    integer    query    申请开始时间，13位时间戳。
  --create_user
    optional    string    query    申请人，该参数只支持在待审批和已审批页面使用。
  --end_time
    optional    integer    query    申请结束时间，13位时间戳。当开始时间和结束时间都不传时，默认查询前7天到当天的数据。
  --limit
    optional    integer    query    分页返回结果，指定每页最大记录数，范围[1,100]。样例: limit=10
    默认值: 10。
  --object_name
    optional    string    query    对象名。
  --object_type
    optional    string    query    审批对象：
    - JOB: 作业
    - SCRIPT: 脚本
    
    默认审批全部对象。
  --offset
    optional    integer    query    分页的起始页，取值范围大于等于0。样例: offset=0
    默认值: 0。
  --status
    optional    string    query    审批状态： 
    - DEVELOPING: 待审批 
    - APPROVED: 已通过 
    - REJECT: 已驳回
    
    默认查询全部的状态
  --type
    optional    string    query    审批类型: 
    - DEVELOPING: 查询待审批信息 
    - FINISHED: 查询已审批信息 
    - APPLY: 查询我的申请页面
    
    默认值：APPLY
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListFactoryWorkspacesApproval --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListFactoryWorkspacesApproval --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "apply_id": "value",
    "approver_name": "value",
    "begin_time": 1,
    "create_user": "value",
    "end_time": 1,
    "limit": 1,
    "object_name": "value",
    "object_type": "value",
    "offset": 1,
    "status": "value",
    "type": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListFactoryWorkspacesApproval --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_apply_search_list.[N].actual_approver
    string    当前审批人。
  job_apply_search_list.[N].apply_id
    string    审批单ID。
  job_apply_search_list.[N].approval_msg
    string    审核信息。
  job_apply_search_list.[N].approval_time
    integer    审批时间。
  job_apply_search_list.[N].approver_name
    string    审批人。
  job_apply_search_list.[N].change_type
    string    作业或脚本变更类型：修改或者删除。
  job_apply_search_list.[N].create_user
    string    申请人。
  job_apply_search_list.[N].object_id
    string    审批对象ID。
  job_apply_search_list.[N].object_name
    string    作业或者脚本名称。
  job_apply_search_list.[N].object_type
    string    审批对象类型：作业或者脚本。
  job_apply_search_list.[N].status
    string    审批状态。
  job_apply_search_list.[N].submit_time
    integer    审批提交时间。
  total
    integer    审批总数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_apply_search_list": [
    {
      "actual_approver": "ei_dlf_l00341563",
      "apply_id": "1453353598867083264",
      "approval_msg": "ok",
      "approval_time": 1766548111000,
      "approver_name": "ei_dlf_l00341563",
      "change_type": "MODIFY",
      "create_user": "ei_dlf_l00341563",
      "object_id": "935353",
      "object_name": "job_6204",
      "object_type": "JOB",
      "status": "APPROVED",
      "submit_time": 1766548100000
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.5013",
  "error_msg": "The request param is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
