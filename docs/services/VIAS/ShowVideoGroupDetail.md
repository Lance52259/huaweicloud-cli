# ShowVideoGroupDetail

获取视频源分组详情

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/video-group/{{video_group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --video_group_id
    required    string    path    视频源分组id，只能由小写英文字母(a~z)、数字(0~9)、中划线(-)、下划线(\_)组成长度范围是[4,36]
```

## 请求示例

```bash
hcloud VIAS ShowVideoGroupDetail --cli-profile=profileName --project_id=value --video_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  video_group_id
    string    视频源所在分组id
  video_group_name
    string    视频源所在分组名称
  description
    string    视频源所在分组描述
  access_type
    string    接入方式（cloud、edge）
  create_at
    integer    创建时间
  modify_at
    integer    修改时间
  num_video_source
    integer    视频源数量
  group_status.num_online
    integer    在线视频源数量
  group_status.num_exception
    integer    异常视频源数量
  group_status.num_offline
    integer    离线视频源数量
  num_batch_task
    integer    已配置批量作业数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_type": "cloud",
  "create_at": 1680773327730,
  "description": "",
  "group_status": {
    "num_exception": 0,
    "num_offline": 0,
    "num_online": 2
  },
  "modify_at": 1680773463291,
  "num_batch_task": 0,
  "num_video_source": 2,
  "video_group_id": "xxxxxxx-xxxxxxx-xxxxxxx-xxxxx-xxxxxx",
  "video_group_name": "test000"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
