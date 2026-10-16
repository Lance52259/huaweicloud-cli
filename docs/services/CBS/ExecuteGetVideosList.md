# ExecuteGetVideosList

该接口用于获取视频列表。

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-human/video`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    范围：大于等于1
    默认：10
  --name
    required    string    query    长度小于63
  --offset
    required    integer    query    范围：大于等于0
    默认：0
```

## 请求示例

```bash
hcloud CBS ExecuteGetVideosList --cli-profile=profileName --project_id=value --limit=1 --name=value --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quota
    integer    配额
  total
    integer    总数
  offset
    integer    偏移
  count
    integer    返回数量
  videos.[N]
    array<string>    视频列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 10,
  "offset": 0,
  "quota": 1000,
  "total": 808,
  "videos": [
    {
      "create_time": "2022-11-07T08:47:03Z",
      "id": "b70c0828-c65b-4029-ac9f-f2d9b48af998",
      "name": "test1111",
      "status": 0,
      "update_time": "2022-11-07T08:47:03Z",
      "vttSubtitles": ""
    },
    {
      "create_time": "2022-11-05T03:21:15Z",
      "id": "62dbb1d5-0dca-4111-9cd1-e8c469ccb35e",
      "name": "金融开场",
      "status": 0,
      "update_time": "2022-11-05T09:30:33Z",
      "vttSubtitles": ""
    },
    {
      "create_time": "2022-11-04T10:48:34Z",
      "id": "c9153c98-e65c-4d81-bf70-2defc6eac7a7",
      "name": "123",
      "status": 0,
      "update_time": "2022-11-04T10:48:54Z",
      "vttSubtitles": ""
    },
    {
      "create_time": "2022-11-04T01:35:46Z",
      "id": "368e9b92-f729-40df-8e9e-600f097338b7",
      "name": "1243",
      "status": 0,
      "update_time": "2022-11-04T01:35:46Z",
      "vttSubtitles": ""
    },
    {
      "create_time": "2022-11-03T01:26:46Z",
      "id": "5e3d7978-b3e5-4a47-85e9-9030646fb42c",
      "name": "金融数字人_女",
      "status": 0,
      "update_time": "2022-11-03T01:58:59Z",
      "vttSubtitles": ""
    },
    {
      "create_time": "2022-11-01T03:19:58Z",
      "id": "22b28bdd-904f-4caa-bb7f-5b99f0f86464",
      "name": "医疗直播test",
      "status": 0,
      "update_time": "2022-11-01T03:19:58Z",
      "vttSubtitles": ""
    },
    {
      "create_time": "2022-10-28T17:19:59Z",
      "id": "9db55e89-cbea-4435-bad2-12a4939b999e",
      "name": "1029-9",
      "status": 2,
      "subtitle_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/0ce6d7250680f3fc2f7ec014b1312846/9db55e89-cbea-4435-bad2-12a4939b999e/subtitle.srt?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668841007\u0026Signature=StGpU6T3P8NP0tUkH7ClQYUMkno%3D",
      "update_time": "2022-11-03T12:54:18Z",
      "video_shot": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/0ce6d7250680f3fc2f7ec014b1312846/9db55e89-cbea-4435-bad2-12a4939b999e/output.jpg?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668841007\u0026Signature=L6l0YSYS8ZhZJvoPNypY5aTY6dM%3D",
      "video_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/0ce6d7250680f3fc2f7ec014b1312846/9db55e89-cbea-4435-bad2-12a4939b999e/output.mp4?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668841007\u0026Signature=jUXCvGK42NYVo25%2F48%2B7e0w9d3w%3D",
      "vttSubtitles": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/0ce6d7250680f3fc2f7ec014b1312846/9db55e89-cbea-4435-bad2-12a4939b999e/subtitle.vtt?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668841007\u0026Signature=StGpU6T3P8NP0tUkH7ClQYUMkno%3D"
    },
    {
      "create_time": "2022-10-28T17:00:47Z",
      "id": "a3fb8e4e-9e1f-4e3b-ac78-df803779e6f1",
      "name": "1029-8",
      "status": 2,
      "subtitle_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/0ce6d7250680f3fc2f7ec014b1312846/a3fb8e4e-9e1f-4e3b-ac78-df803779e6f1/subtitle.srt?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668841007\u0026Signature=Oy%2FYXrnbT9ErO6AyppsihSliwzI%3D",
      "update_time": "2022-10-28T17:22:51Z",
      "video_shot": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/0ce6d7250680f3fc2f7ec014b1312846/a3fb8e4e-9e1f-4e3b-ac78-df803779e6f1/output.jpg?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668841007\u0026Signature=dJo0XErMXwSNh2DzlnklxXwgkME%3D",
      "video_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/0ce6d7250680f3fc2f7ec014b1312846/a3fb8e4e-9e1f-4e3b-ac78-df803779e6f1/output.mp4?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668841007\u0026Signature=RBjrHBIXR1F2rx5c4g3H1EBqXFw%3D",
      "vttSubtitles": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/0ce6d7250680f3fc2f7ec014b1312846/a3fb8e4e-9e1f-4e3b-ac78-df803779e6f1/subtitle.vtt?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668841007\u0026Signature=Oy%2FYXrnbT9ErO6AyppsihSliwzI%3D"
    },
    {
      "create_time": "2022-10-28T16:57:49Z",
      "id": "110542d7-635b-4969-9955-1c4b88b57609",
      "name": "1029-7",
      "status": 2,
      "subtitle_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/0ce6d7250680f3fc2f7ec014b1312846/110542d7-635b-4969-9955-1c4b88b57609/subtitle.srt?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668841007\u0026Signature=WjDYuPguFZmcaY4hMtXnW3KZSZs%3D",
      "update_time": "2022-10-28T17:00:55Z",
      "video_shot": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/0ce6d7250680f3fc2f7ec014b1312846/110542d7-635b-4969-9955-1c4b88b57609/output.jpg?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668841007\u0026Signature=%2FiXO7IZIH1uyZZYEkdDNK1BbqXo%3D",
      "video_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/0ce6d7250680f3fc2f7ec014b1312846/110542d7-635b-4969-9955-1c4b88b57609/output.mp4?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668841007\u0026Signature=8yscS%2FYrdLqO1mIVb7PrI5O0xIw%3D",
      "vttSubtitles": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/0ce6d7250680f3fc2f7ec014b1312846/110542d7-635b-4969-9955-1c4b88b57609/subtitle.vtt?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668841007\u0026Signature=WjDYuPguFZmcaY4hMtXnW3KZSZs%3D"
    },
    {
      "create_time": "2022-10-28T16:28:35Z",
      "id": "c8a50ddd-67b7-46a2-9e36-565d9b70c880",
      "name": "1029-11",
      "status": 2,
      "subtitle_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/0ce6d7250680f3fc2f7ec014b1312846/c8a50ddd-67b7-46a2-9e36-565d9b70c880/subtitle.srt?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668841007\u0026Signature=7A7afJib2jI6%2BTCj%2FMTz6JobKt0%3D",
      "update_time": "2022-10-28T17:01:35Z",
      "video_shot": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/0ce6d7250680f3fc2f7ec014b1312846/c8a50ddd-67b7-46a2-9e36-565d9b70c880/output.jpg?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668841007\u0026Signature=qKrn%2FJaqm1rSLtU2TMOPoLuVdBY%3D",
      "video_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/0ce6d7250680f3fc2f7ec014b1312846/c8a50ddd-67b7-46a2-9e36-565d9b70c880/output.mp4?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668841007\u0026Signature=SETUdTZEZdrHuA2POEkq5iHW%2BVY%3D",
      "vttSubtitles": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/0ce6d7250680f3fc2f7ec014b1312846/c8a50ddd-67b7-46a2-9e36-565d9b70c880/subtitle.vtt?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668841007\u0026Signature=7A7afJib2jI6%2BTCj%2FMTz6JobKt0%3D"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CBS.0003",
  "error_msg": "This resource Id:[33dbe0e2-bb9b-4efc-a420-34acd78a5bb6] does not exist."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CBS.0004",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
