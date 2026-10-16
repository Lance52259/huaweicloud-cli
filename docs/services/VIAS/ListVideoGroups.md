# ListVideoGroups

获取视频源分组列表

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/video-group/groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --access_type
    optional    array<string>    query    根据接入方式筛选（可多选），可选值（cloud、edge）
  --has_task
    optional    boolean    query    是否有批量作业
  --is_paged
    optional    boolean    query    是否分页
  --name
    optional    string    query    模糊查找参数，可以按分组名称进行模糊查找
  --order_by
    optional    string    query    排序顺序，可选，默认倒序，可选值（desc、asc）
  --page_num
    optional    integer    query    第几页
  --page_size
    optional    integer    query    分页每页显示的条目
  --sort_name
    optional    string    query    排序项。可选，可选值（create_at、modify_at、num_video_source、num_task）
  --status
    optional    string    query    状态level筛选，可选值（1、2、9）
  --type
    optional    array<string>    query    视频源类型筛选（可多选）[类型:obs、vcn、url、restful、camera](tag:hc)[类型:obs、vcn、url、restful、camera、VIDEO_PLATFORM、VIDEO_IMAGE_DB、RTSP_STREAM](tag:hcs)
```

## 请求示例

1. 执行 `hcloud VIAS ListVideoGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIAS ListVideoGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "access_type": [
      "value1"
    ],
    "has_task": true,
    "is_paged": true,
    "name": "value",
    "order_by": "value",
    "page_num": 1,
    "page_size": 1,
    "sort_name": "value",
    "status": "value",
    "type": [
      "value1"
    ]
  }
}
```

```bash
hcloud VIAS ListVideoGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  video_group_number
    integer    分组数量
  total_number
    integer    视频源分组总数
  quota_number
    integer    视频源分组最大限额
  video_group_list.[N].video_group_id
    string    视频源分组id
  video_group_list.[N].video_group_name
    string    视频源分组名称
  video_group_list.[N].num_video_source
    integer    视频源数量
  video_group_list.[N].group_status.num_online
    integer    在线视频源数量
  video_group_list.[N].group_status.num_exception
    integer    异常视频源数量
  video_group_list.[N].group_status.num_offline
    integer    离线视频源数量
  video_group_list.[N].access_type
    string    接入方式
  video_group_list.[N].create_at
    integer    创建时间
  video_group_list.[N].modify_at
    integer    最后一次修改时间
  video_group_list.[N].num_batch_task
    integer    已配置批量作业数量
  video_group_list.[N].type
    string    分组中视频源类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"video_group_number\": 23,\n  \"total_number\": 23,\n  \"quota_number\": 200,\n  \"video_group_list\": [\n    {\n      \"video_group_id\": \"a9334780-a53c-454e-a3c1-259c54678ec1\",\n      \"video_group_name\": \"test000\",\n      \"num_video_source\": 2,\n      \"group_status\": {\n        \"num_online\": 2,\n        \"num_exception\": 0,\n        \"num_offline\": 0\n      },\n      \"access_type\": \"cloud\",\n      \"create_at\": 1680773327730,\n      \"modify_at\": 1680773463291,\n      \"num_batch_task\": 0,\n      \"type\": \"restful\"\n    }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
