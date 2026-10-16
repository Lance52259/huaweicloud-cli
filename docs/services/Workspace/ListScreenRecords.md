# ListScreenRecords

查询录屏记录列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/screen-records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_id
    optional    string    query    根据桌面ID过滤结果。
  --desktop_names
    optional    string    query    桌面名称列表，多个名称用英文逗号分割，最多支持100个桌面名称
  --end_time
    optional    string    query    结束时间，格式为yyyy-MM-dd HH:mm:ss（UTC时间，不传查默认最近15天）。
  --limit
    optional    integer    query    用于分页查询，返回录屏记录数量的限制。默认100。范围0~1000。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，从0开始。
  --sort_field
    optional    string    query    用于排序，表示按照哪个字段排序。取值为录屏属性start_time字段。
  --sort_type
    optional    string    query    用于排序，表示升序还是降序，取值为asc和desc。与sort_field一起组合使用。
  --start_time
    optional    string    query    开始时间，格式为yyyy-MM-dd HH:mm:ss（UTC时间，不传查默认最近15天）。
  --status
    optional    string    query    录屏状态。
    - RECORDING：录制中。
    - REC_COMPLETED：录制完成。
    - UPLOADING：上传中。
    - UPLOAD_COMPLETED：上传完成。
  --type
    optional    string    query    录屏类型。
    - FULL：全程录屏。
    - INTERVAL：间隔录屏。
    - OPERATION：用户操作录屏。
    - SESSION：监听会话生命周期录屏。
  --username
    optional    string    query    根据用户名称过滤结果。
```

## 请求示例

1. 执行 `hcloud Workspace ListScreenRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListScreenRecords --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desktop_id": "value",
    "desktop_names": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value",
    "start_time": "value",
    "status": "value",
    "type": "value",
    "username": "value"
  }
}
```

```bash
hcloud Workspace ListScreenRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  screen_records.[N].id
    string    主键UUID。
  screen_records.[N].desktop_id
    string    桌面ID。
  screen_records.[N].desktop_name
    string    桌面名称。
  screen_records.[N].desktop_pool_id
    string    桌面池ID。
  screen_records.[N].username
    string    用户名称。
  screen_records.[N].size
    integer    文件大小（Byte）。
  screen_records.[N].type
    string    录屏类型。
    - FULL：全程录屏。
    - INTERVAL：间隔录屏。
    - OPERATION：用户操作录屏。
    - SESSION：监听会话生命周期录屏。
  screen_records.[N].status
    string    录屏状态。
    - RECORDING：录制中。
    - REC_COMPLETED：录制完成。
    - REC_FAILED：录制失败。
    - UPLOADING：上传中。
    - UPLOAD_COMPLETED：上传完成。
    - UPLOAD_FAILED：上传失败。
  screen_records.[N].policy_id
    string    策略ID。
  screen_records.[N].obs_bucket
    string    OBS桶名称。
  screen_records.[N].file_directory
    string    文件目录。
  screen_records.[N].video_filename
    string    录屏文件名称。
  screen_records.[N].video_file_sha256
    string    录屏文件sha256。
  screen_records.[N].event_filename
    string    事件文件名称。
  screen_records.[N].event_file_sha256
    string    事件文件sha256。
  screen_records.[N].start_time
    string    开始时间（2024-10-15T10:04:41.263Z）。
  screen_records.[N].end_time
    string    结束时间（2024-10-15T11:04:41.263Z）。
  screen_records.[N].update_time
    string    更新时间（2024-10-15T11:04:41.263Z）。
  screen_records.[N].duration
    integer    视频时长（秒）。
  screen_records.[N].upload_type
    string    上传类型。
  screen_records.[N].site_type
    string    站点类型。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "screen_records": [
    {
      "desktop_id": "7f1ac068-xxxx-xxxx-xxxx-535f4b315958",
      "desktop_name": "desktop01",
      "desktop_pool_id": "3cjh2068-xxxx-xxxx-xxxx-535f4b315364",
      "duration": 3000,
      "end_time": "2024-03-12 12:52:01",
      "event_filename": "video_089b2f9a3d80d3062f24c00ca4ed5cbd_wanghaha_xxxxx.mp4",
      "id": "8ac225c2781f230a01781f29b2e7xxxx",
      "size": 546,
      "start_time": "2024-03-12 12:02:01",
      "status": "已上传",
      "type": "全程录屏",
      "update_time": "2024-03-12 12:58:34",
      "username": "chenxxx",
      "video_filename": "video_089b2f9a3d80d3062f24c00ca4ed5cbd_wanghaha_xxxxx.mp4"
    },
    {
      "desktop_id": "7f1ac068-xxxx-xxxx-xxxx-535f4b315959",
      "desktop_name": "desktop02",
      "desktop_pool_id": "d3b82068-xxxx-xxxx-xxxx-535f4b315f3j",
      "duration": 3620,
      "end_time": "2024-09-30 12:02:26",
      "event_filename": "video_089b2f9a3d80d3062f24c00ca4ed5cbd_wanghaha_yyyyy.mp4",
      "id": "8ac225c2781edb0d01781edde3f4xxxx",
      "size": 639,
      "start_time": "2024-09-30 11:02:06",
      "status": "已上传",
      "type": "间隔录屏",
      "update_time": "2024-09-30 13:06:12",
      "username": "wanghaha",
      "video_filename": "video_089b2f9a3d80d3062f24c00ca4ed5cbd_wanghaha_yyyyy.mp4"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
