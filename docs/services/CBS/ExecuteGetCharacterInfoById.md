# ExecuteGetCharacterInfoById

获取形象详情

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-human/characters/{{character_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --character_id
    required    string    path    形象id
```

## 请求示例

```bash
hcloud CBS ExecuteGetCharacterInfoById --cli-profile=profileName --project_id=value --character_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    string    创建时间
  update_time
    string    更新时间
  character_name
    string    形象的个人姓名
  gender
    integer    -
  id
    string    形象id
  name
    string    形象名
  photo_url
    string    形象obs地址
  posture
    integer    姿态：
    0：站姿全身
    1：站姿半身
    2：坐姿全身
    3：坐姿半身
  train_finish_time_estimate
    string    估算的训练结束时间
  train_start_time
    string    训练开始时间
  train_status
    integer    训练状态：
    0：预处理
    1：训练中
    2：训练成功
    3：训练失败
    4：预览视频生成中
  type
    integer    形象类型：
    0：预制形象
    1：用户自定义形象
  center_photo_url
    string    形象在中心时的图片obs 地址
  error_msg
    string    合成错误信息
  left_photo_url
    string    形象在左时的图片obs 地址
    考虑兼容性：如果为null，形象无法使用左右配置
  preview_video_url
    string    预览视频
  right_photo_url
    string    形象在右时的图片obs 地址
    考虑兼容性：如果为null，形象无法使用左右配置
  best_img_quality_preview_url
    string    显示效果最佳预览
  best_lip_sync_preview_url
    string    音唇同步最佳预览
  best_mouth_rec_preview_url
    string    嘴巴部分效果最佳
  have_segment_data
    boolean    是否有人像分割数据
  initial_video_url
    string    合成原始视频地址
  background_url
    string    抠图背景地址
  model
    integer    0: best img quality
    1: best lip sync
    2: best mouth rec
  charater_position.x
    integer    从左上为0点出发的横坐标
  charater_position.y
    string    从左上为0点出发的纵坐标
  charater_dimension.height
    string    角色的高度
  charater_dimension.width
    string    角色的宽度
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "center_photo_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/character/725/standing/xiaoya_suit_grey_stand_all.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668842857\u0026Signature=c8MtJfc9mVgtlnaolz7WIIu3EsI%3D",
  "character_name": "小娅",
  "create_time": "2022-07-29T10:19:48Z",
  "gender": 1,
  "id": "xiaoya_suit_grey_stand",
  "left_photo_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/character/725/standing/xiaoya_suit_grey_stand_all.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668842857\u0026Signature=c8MtJfc9mVgtlnaolz7WIIu3EsI%3D",
  "name": "正装深色西装",
  "photo_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/character/725/photo/xiaoya_suit_grey_stand.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668842776\u0026Signature=fDyxWr%2BfboUYcy7iy1CVvTsNNaY%3D",
  "posture": 0,
  "preview_video_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/character/725/preview_video/xiaoya_suit_grey_stand.mp4?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668842857\u0026Signature=%2FxFhG49w%2BmONrB1HVwjH1PLL4dI%3D",
  "right_photo_url": "https://cbs-digital-human-cn-north-4.obs.cn-north-4.myhuaweicloud.com:443/character/725/standing/xiaoya_suit_grey_stand_all.png?AccessKeyId=EHAEEDH1I4LVACFHO5IB\u0026Expires=1668842857\u0026Signature=c8MtJfc9mVgtlnaolz7WIIu3EsI%3D",
  "train_finish_time_estimate": "2022-07-26T09:16:50Z",
  "train_status": 2,
  "type": 0,
  "update_time": "2022-07-29T10:19:48Z"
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
