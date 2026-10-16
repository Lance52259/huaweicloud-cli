# ListFactoryPendingItems

查询待发布包列表

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/pending-items`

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
  --end_time
    optional    string    query    结束时间。
  --item_name
    optional    string    query    任务名称。
  --limit
    optional    integer    query    分页返回结果，指定每页最大记录数。范围[1,100]
    默认值：10
  --offset
    optional    integer    query    分页列表的页数，默认值为0。取值范围大于等于0。
  --start_time
    optional    string    query    开始时间。
  --submit_user_name
    optional    string    query    提交人。
  --task_type
    optional    string    query    任务类型。
  --update_type
    optional    string    query    变更类型。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListFactoryPendingItems --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListFactoryPendingItems --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "item_name": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "submit_user_name": "value",
    "task_type": "value",
    "update_type": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListFactoryPendingItems --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].deployed_version
    integer    已发布节点版本
  data.[N].item_name
    string    任务名称
  data.[N].package_flag
    integer    打包状态，0表示未打包。
  data.[N].pending_item_id
    string    待发布包ID
  data.[N].pending_version
    integer    待发布包版本
  data.[N].project_id
    string    租户id+空间id
  data.[N].submit_timestamp
    integer    提交时间
  data.[N].submit_user_id
    string    提交人id
  data.[N].submit_user_name
    string    提交人名称
  data.[N].task_id
    string    任务id
  data.[N].task_type
    integer    任务类型，取值为1和2。
    1: job
    2: script
  data.[N].update_type
    integer    变更类型，取值为1，2和3.
    1: 新增
    2: 变更
    3: 删除
  total
    integer    待发布包数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "deployed_version": 0,
      "item_name": "job_0242",
      "package_flag": 0,
      "pending_item_id": "4",
      "pending_version": 1,
      "project_id": "62099355b894428e8916573ae635f1f9-workspace-e265f808151d458bb7967e0aaf42d146",
      "submit_timestamp": 1747106103570,
      "submit_user_id": "f8ccc2ff3c7748e8a7bfede38ae1cffa",
      "submit_user_name": "fengqijie",
      "task_id": "451",
      "task_type": 1,
      "update_type": 1
    },
    {
      "deployed_version": 0,
      "item_name": "job_0994",
      "package_flag": 0,
      "pending_item_id": "3",
      "pending_version": 1,
      "project_id": "62099355b894428e8916573ae635f1f9-workspace-e265f808151d458bb7967e0aaf42d146",
      "submit_timestamp": 1747106092403,
      "submit_user_id": "f8ccc2ff3c7748e8a7bfede38ae1cffa",
      "submit_user_name": "fengqijie",
      "task_id": "450",
      "task_type": 1,
      "update_type": 1
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.3051",
  "error_msg": "The request parameter is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
