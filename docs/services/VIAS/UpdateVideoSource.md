# UpdateVideoSource

修改视频源

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/source/{{video_source_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --video_source_id
    required    string    path    已创建成功的视频源id，只能由小写英文字母(a~z,)、数字(0~9)、中划线(-)、下划线(\_)长度范围为[4, 36]
  --type_config
    required    string    body    视频源配置信息xml
    url形式：
    \<type>URL\</type>
    \<config>
    \<URL_ADDRESS>\</URL_ADDRESS>
    \</config>
    vcn形式：
    \<type>VCN\</type>
    \<config>
    <DATA_SOURCE_ID>\</DATA_SOURCE_ID>
    <STREAM_TYPE>\</STREAM_TYPE>
    \<IP>\</IP>
    \<PORT>\</PORT>
    <USER_NAME>\</USER_NAME>
    \<PASSWORD>\</PASSWORD>
    \</config>
    restful形式：
    \<type>RESTFUL\</type>
    \<config>
    <HTTP_CHECK>\</HTTP_CHECK>
    \<URL>\</URL>
    <RTSP_URL>\</RTSP_URL>
    \</config>
    camera形式：
    \<type>CAMERA\</type>
    \<config>
    \<EDGE_CAMERA_ID>\</EDGE_CAMERA_ID>
    \</config>
  --video_source_name
    required    string    body    视频源名称，只支持中文、英文字母（a-z,A-Z）、数字、特殊字符（空格.-_() （）），不能以空格开头和结尾
  --latitude
    optional    string    body    视频源的地理位置信息，纬度，-90.00000~90.00000
  --longitude
    optional    string    body    视频源的地理位置信息，经度，-180.00000~180.00000
  --tag.[N]
    optional    array<string>    body    视频源标签，标签最多选择4个，标签内容只能由中文， 英文字母(a~z, A~Z)、数字(0~9)、中划线(-)、下划线(_)组成, 
    最小长度：1
    最大长度：10
```

## 请求示例

1. 执行 `hcloud VIAS UpdateVideoSource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIAS UpdateVideoSource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "latitude": "value",
    "longitude": "value",
    "tag": [
      {}
    ],
    "type_config": "value",
    "video_source_name": "value"
  },
  "path": {
    "project_id": "value",
    "video_source_id": "value"
  }
}
```

```bash
hcloud VIAS UpdateVideoSource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  video_source_name
    string    视频源名称，只支持中文、英文字母（a-z,A-Z）、数字、特殊字符（空格.-_() （）），不能以空格开头和结尾
    最小长度：1
    最大长度：100
  access_type
    string    接入类型（cloud、edge）
  status.status
    string    视频源状态
  status.name
    string    状态中文名
  status.level
    string    状态等级（用于前端图片颜色匹配）
  type
    string    [类型:obs、vcn、url、restful、camera](tag:hc)[类型:obs、vcn、url、restful、camera、VIDEO_PLATFORM、VIDEO_IMAGE_DB、RTSP_STREAM](tag:hcs)
  latitude
    string    视频源的地理位置信息，纬度，-90.00000~90.00000
  longitude
    string    视频源的地理位置信息，经度，-180.00000~180.00000
  create_at
    integer    创建时间
  type_config
    string    视频源配置信息xml
  video_packages.[N].video_group_id
    string    视频源所在分组id
  video_packages.[N].video_group_name
    string    视频源所在分组名称
  video_packages.[N].description
    string    视频源所在分组描述
  video_packages.[N].access_type
    string    接入方式（cloud、edge）
  video_packages.[N].create_at
    integer    创建时间
  video_packages.[N].modify_at
    integer    修改时间
  video_packages.[N].num_video_source
    integer    视频源数量
  video_packages.[N].group_status.num_online
    integer    在线视频源数量
  video_packages.[N].group_status.num_exception
    integer    异常视频源数量
  video_packages.[N].group_status.num_offline
    integer    离线视频源数量
  video_packages.[N].num_batch_task
    integer    已配置批量作业数量
  service_config_templates.[N].name
    string    算法服务名称
  service_config_templates.[N].roi
    string    公共roi
  service_config_templates.[N].serviceConfig
    string    算法服务公共配置
  service_config_templates.[N].createAt
    integer    创建时间
  service_config_templates.[N].modifyAt
    integer    修改时间
  service_config_templates.[N].numTask
    integer    已运行算法数量
  stream_path
    string    流地址
  image
    string    视频源截图的base64转码
  tag.[N]
    array<string>    视频源标签，标签最多选择4个，标签内容只能由中文， 英文字母(a~z, A~Z)、数字(0~9)、中划线(-)、下划线(_)组成,
    最小长度：1
    最大长度：10
  scene_recommend.[N]
    array<string>    智能算法推荐的标签
  video_source_quality.[N]
    array<string>    视频源的视频流质量：
    Blurry：画面模糊；
    ColorDistortion：画面颜色失真；
    AbnormalLight：画面光线异常；
    ScreenSplash：画面花屏异常；
    ScreenJitter：画面抖动；
    ScreenMovement：画面移动；
    SceneUpheaval：画面剧变；
    ScreenFreeze：画面冻结；
    BlackScreen：黑屏；
    SnowNoise：雪花噪声；
    Occlude：遮挡;
    GrayScreen：灰屏；ScreenSmudge：画面污迹
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_type": "cloud",
  "create_at": 1680772763191,
  "device_id": "1680772763191",
  "latitude": "",
  "longitude": "",
  "scene_recommend": [],
  "status": {
    "level": "1",
    "name": "在线",
    "status": "Online"
  },
  "stream_path": "rtsp://12.12.12.12:333",
  "tag": [
    "1"
  ],
  "type": "url",
  "type_config": "\u003ctype_config\u003e        \u003curl_address\u003ertsp://12.12.12.12:333\u003c/url_address\u003e      \u003c/type_config\u003e",
  "video_source_name": "url_test",
  "video_source_quality": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
