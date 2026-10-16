# ExecuteGetCharacters

TODO:

本期不做形象进度

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-human/characters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --character_name
    optional    string    query    -
  --gender
    optional    string    query    性别
  --limit
    optional    string    query    -
  --offset
    optional    string    query    -
  --support_interact
    optional    boolean    query    是否只获取支持交互式的数字人；默认：false 获取全部
  --train_status
    optional    integer    query    训练状态：
    0：预处理
    1：训练中
    2：训练成功
    3：训练失败
    4：预览视频生成中
  --type
    optional    integer    query    形象类型：
    0：预制形象
    1：用户自定义形象
```

## 请求示例

1. 执行 `hcloud CBS ExecuteGetCharacters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBS ExecuteGetCharacters --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "character_name": "value",
    "gender": "value",
    "limit": "value",
    "offset": "value",
    "support_interact": true,
    "train_status": 1,
    "type": 1
  }
}
```

```bash
hcloud CBS ExecuteGetCharacters --cli-profile=profileName --cli-jsonInput=request.json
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
  characters.[N]
    array<string>    形象
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "characters": [
    {
      "character_name": "小娅",
      "create_time": "2022-07-29T10:19:48Z",
      "gender": 1,
      "id": "xiaoya_suit_grey_stand",
      "name": "正装深色西装",
      "photo_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/character/725/photo/xiaoya_suit_grey_stand.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668842776\u0026Signature=fDyxWr%2BfboUYcy7iy1CVvTsNNaY%3D",
      "posture": 0,
      "train_finish_time_estimate": "2022-07-26T09:16:50Z",
      "train_status": 2,
      "type": 0,
      "update_time": "2022-07-29T10:19:48Z"
    },
    {
      "character_name": "小娅",
      "create_time": "2022-07-27T10:19:48Z",
      "gender": 1,
      "id": "xiaoya_dress_white_stand",
      "name": "正装白裙",
      "photo_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/character/725/photo/xiaoya_dress_white_stand.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668842776\u0026Signature=hw7DZXV1n%2BTKzQ0QWcgZjSbRvRM%3D",
      "posture": 0,
      "train_finish_time_estimate": "2022-07-26T09:17:26Z",
      "train_status": 2,
      "type": 0,
      "update_time": "2022-07-27T10:19:48Z"
    },
    {
      "character_name": "小娅",
      "create_time": "2022-07-26T12:19:48Z",
      "gender": 1,
      "id": "xiaoya_suit_black_stand",
      "name": "正装黑裙",
      "photo_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/character/725/photo/xiaoya_suit_black_stand.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668842776\u0026Signature=dwgBR0K3IgrLM1JdneP9ryx89qE%3D",
      "posture": 0,
      "train_finish_time_estimate": "2022-07-26T09:10:24Z",
      "train_status": 2,
      "type": 0,
      "update_time": "2022-07-26T10:19:48Z"
    },
    {
      "character_name": "小娅",
      "create_time": "2022-07-25T10:19:48Z",
      "gender": 1,
      "id": "xiaoya_dress_pink_stand",
      "name": "休闲粉裙",
      "photo_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/character/725/photo/xiaoya_dress_pink_stand.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668842776\u0026Signature=FYg9CN5QLtHLDaGunGFzWZBexSg%3D",
      "posture": 0,
      "train_finish_time_estimate": "2022-07-26T09:17:55Z",
      "train_status": 2,
      "type": 0,
      "update_time": "2022-07-26T10:19:48Z"
    },
    {
      "character_name": "小娅",
      "create_time": "2022-07-24T10:19:48Z",
      "gender": 1,
      "id": "xiaoya_cheongsam_yellow_stand",
      "name": "正装旗袍",
      "photo_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/character/725/photo/xiaoya_cheongsam_yellow_stand.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668842776\u0026Signature=NG4NojejfYinctOZIJ%2BwwrVlBUY%3D",
      "posture": 0,
      "train_finish_time_estimate": "2022-07-26T09:18:22Z",
      "train_status": 2,
      "type": 0,
      "update_time": "2022-07-25T10:19:48Z"
    },
    {
      "character_name": "小娅",
      "create_time": "2022-07-23T10:19:48Z",
      "gender": 1,
      "id": "xiaoya_uniform_blue_stand",
      "name": "正装蓝衬衫",
      "photo_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/character/725/photo/xiaoya_uniform_blue_stand.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668842776\u0026Signature=fNqACj44N3WaDCAbQL8FwaOz56U%3D",
      "posture": 0,
      "train_finish_time_estimate": "2022-07-26T09:18:57Z",
      "train_status": 2,
      "type": 0,
      "update_time": "2022-07-24T10:19:48Z"
    },
    {
      "character_name": "小娅",
      "create_time": "2022-07-22T10:19:48Z",
      "gender": 1,
      "id": "xiaoya_suit_white_sit_desk",
      "name": "正装白裙(坐)",
      "photo_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/character/725/photo/xiaoya_suit_white_sit_desk.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668842776\u0026Signature=e3gcaAamlrHR0nFeIwE2vNJR4KY%3D",
      "posture": 3,
      "train_finish_time_estimate": "2022-07-26T09:20:23Z",
      "train_status": 2,
      "type": 0,
      "update_time": "2022-07-23T10:19:48Z"
    },
    {
      "character_name": "小娅",
      "create_time": "2022-07-21T09:19:48Z",
      "gender": 1,
      "id": "xiaoya_suit_black_sit_desk",
      "name": "正装黑裙(坐)",
      "photo_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/character/725/photo/xiaoya_suit_black_sit_desk.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668842776\u0026Signature=ZEZ1J2%2FL%2F1flWeroL5mzSyK%2BJdo%3D",
      "posture": 3,
      "train_finish_time_estimate": "2022-07-22T15:03:00Z",
      "train_status": 2,
      "type": 0,
      "update_time": "2022-07-23T09:19:48Z"
    },
    {
      "character_name": "小娅",
      "create_time": "2022-07-20T09:19:48Z",
      "gender": 1,
      "id": "xiaoya_dress_flower_sit_desk",
      "name": "休闲花裙(坐)",
      "photo_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/character/725/photo/xiaoya_dress_flower_sit_desk.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668842776\u0026Signature=PY2jrIkvEfUUkqPKif30bu4f%2F7Y%3D",
      "posture": 3,
      "train_finish_time_estimate": "2022-07-26T09:22:06Z",
      "train_status": 2,
      "type": 0,
      "update_time": "2022-07-23T09:19:48Z"
    },
    {
      "character_name": "小娅",
      "create_time": "2022-07-19T10:19:48Z",
      "gender": 1,
      "id": "xiaoya_dress_flower_sit_chair",
      "name": "休闲花裙(椅)",
      "photo_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/character/725/photo/xiaoya_dress_flower_sit_chair.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668842776\u0026Signature=1jskYtu5FWT6AUGzgM%2BwTJJJleA%3D",
      "posture": 2,
      "train_finish_time_estimate": "2022-07-26T09:23:09Z",
      "train_status": 2,
      "type": 0,
      "update_time": "2022-07-21T10:19:48Z"
    }
  ],
  "count": 10,
  "deleted_count": 4,
  "offset": 0,
  "quota": 100,
  "total": 19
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
