# ShowScreenRecord

查询录屏详情。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/screen-records/{{record_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --record_id
    required    string    path    录屏记录UUID。
```

## 请求示例

```bash
hcloud Workspace ShowScreenRecord --cli-profile=profileName --project_id=value --record_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    主键UUID。
  desktop_id
    string    桌面ID。
  desktop_name
    string    桌面名称。
  desktop_pool_id
    string    桌面池ID。
  username
    string    用户名称。
  size
    integer    文件大小（Byte）。
  type
    string    录屏类型。
    - FULL：全程录屏。
    - INTERVAL：间隔录屏。
    - OPERATION：用户操作录屏。
    - SESSION：监听会话生命周期录屏。
  status
    string    录屏状态。
    - RECORDING：录制中。
    - REC_COMPLETED：录制完成。
    - REC_FAILED：录制失败。
    - UPLOADING：上传中。
    - UPLOAD_COMPLETED：上传完成。
    - UPLOAD_FAILED：上传失败。
  policy_id
    string    策略ID。
  obs_bucket
    string    OBS桶名称。
  file_directory
    string    文件目录。
  video_filename
    string    录屏文件名称。
  video_file_sha256
    string    录屏文件sha256。
  event_filename
    string    事件文件名称。
  event_file_sha256
    string    事件文件sha256。
  start_time
    string    开始时间（2024-10-15T10:04:41.263Z）。
  end_time
    string    结束时间（2024-10-15T11:04:41.263Z）。
  update_time
    string    更新时间（2024-10-15T11:04:41.263Z）。
  duration
    integer    视频时长（秒）。
  upload_type
    string    上传类型。
  site_type
    string    站点类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "desktop_id": "7f1ac068-xxxx-xxxx-xxxx-535f4b315959",
  "desktop_name": "desktop01",
  "desktop_pool_id": "3cjh2068-xxxx-xxxx-xxxx-535f4b315364",
  "duration": 1826,
  "end_time": "2024-03-12 12:52:01",
  "event_filename": "video_089b2f9a3d80d3062f24c00ca4ed5cbd_wanghaha_yyyxx.mp4",
  "id": "8ac225c2781f230a01781f29b2e7xxxx",
  "size": 4262,
  "start_time": "2024-03-12 12:02:01",
  "status": "RECORDING",
  "type": "FULL",
  "update_time": "2024-03-12 12:52:01",
  "username": "chenxxx",
  "video_filename": "video_089b2f9a3d80d3062f24c00ca4ed5cbd_wanghaha_yyyyy.mp4"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
