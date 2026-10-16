# ShowTranscodingsTemplate

查询直播转码模板

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/template/transcodings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --domain
    required    string    query    推流域名
  --app_name
    optional    string    query    应用名称
  --page
    optional    integer    query    分页编号，默认为0。
  --size
    optional    integer    query    每页记录数。
    
    取值范围：1-100。
    
    默认为10。
```

## 请求示例

1. 执行 `hcloud Live ShowTranscodingsTemplate/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ShowTranscodingsTemplate/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "domain": "value",
    "page": 1,
    "size": 1
  }
}
```

```bash
hcloud Live ShowTranscodingsTemplate/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    查询结果的总元素数量
  domain
    string    播放域名
  templates.[N].app_name
    string    应用名称
  templates.[N].quality_info.[N].templateName
    string    自定义模板名称。
    - 若需要自定义模板名称，请将quality参数设置为userdefine；
    - 多个自定义模板名称之间不能重复；
    - 自定义模板名称不能与其他模板的quality参数重复；
    - 若quality不为userdefine，请勿填写此字段。
  templates.[N].quality_info.[N].quality
    string    包含如下取值：
    - lud： 超高清，系统缺省名称；
    - lhd： 高清，系统缺省名称；
    - lsd： 标清，系统缺省名称；
    - lld： 流畅，系统缺省名称；
    - userdefine： 视频质量自定义。填写userdefine时，templateName字段不能为空。
  templates.[N].quality_info.[N].PVC
    string    是否使用窄带高清转码。默认值：off。
    
    注意：该字段已不再维护，建议使用hdlb。
    
    包含如下取值：
    - off：不启用。
    - on：启用。
  templates.[N].quality_info.[N].hdlb
    string    是否启用高清低码，较PVC相比画质增强。默认值：off。
    
    提示：使用hdlb字段开启高清低码时，PVC字段不生效。
    
    包含如下取值：
    - off：不开启高清低码；
    - on：开启高清低码。
  templates.[N].quality_info.[N].codec
    string    视频编码格式。默认为H264。
    - H264：使用H.264。
    - H265：使用H.265。
  templates.[N].quality_info.[N].width
    integer    视频长边（横屏的宽，竖屏的高）
    
    单位：像素；默认值：0
    - H264 建议取值范围：32-3840，必须为2的倍数 。
    - H265 建议取值范围：320-3840 ，必须为2的倍数。
    
    注意：width和height全为0，则输出分辨率和源一致；width和height只有一个为0， 则分辨率按非0项的比例缩放。
  templates.[N].quality_info.[N].height
    integer    视频短边（横屏的高，竖屏的宽）
    
    单位：像素；默认值：0
    - H264 建议取值范围：32-2160，必须为2的倍数。
    - H265 建议取值范围：240-2160，必须为2的倍数。
    
    注意：width和height全为0，则输出分辨率和源一致；width和height只有一个为0， 则分辨率按非0项的比例缩放。
  templates.[N].quality_info.[N].bitrate
    integer    转码视频的码率
    
    单位：Kbps
    
    取值范围：40-30000
  templates.[N].quality_info.[N].video_frame_rate
    integer    转码视频帧率
    
    单位：fps
    
    默认值：0
    
    取值范围：0-60，0表示保持帧率不变。
  templates.[N].quality_info.[N].protocol
    string    转码输出支持的协议类型。默认为RTMP。当前只支持RTMP。
    
    包含如下取值：
    - RTMP
  templates.[N].quality_info.[N].iFrameInterval
    integer    最大I帧间隔
    
    单位：帧数
    
    取值范围：[0, 500]，默认值：50
    
    注意：若希望通过iFrameInterval设置i帧间隔，请将gop设为0，或不传gop参数。
  templates.[N].quality_info.[N].gop
    integer    按时间设置I帧间隔
    
    单位：秒
    
    取值范围：[0,10]，默认值：2
    
    注意：gop不为0时，则以gop设置i帧间隔，iFrameInterval字段不生效。
  templates.[N].quality_info.[N].bitrate_adaptive
    string    自适应码率参数，默认值：off。
    
    包含如下取值：
    - off：关闭码率自适应，目标码率按设定的码率输出；
    - minimum：目标码率按设定码率和源文件码率最小值输出（即码率不上扬）；
    - adaptive：目标码率按源文件码率自适应输出。
  templates.[N].quality_info.[N].i_frame_policy
    string    编码输出I帧策略，默认值：auto。
    
    包含如下取值：
    - auto：I帧按设置的gop时长输出；
    - strictSync：编码输出I帧完全和源保持一致（源是I帧则编码输出I帧，源不是I帧则编码非I帧），设置该参数后gop时长设置无效。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain": "play.example.huawei.com",
  "templates": [
    {
      "app_name": "live",
      "quality_info": [
        {
          "PVC": "off",
          "bitrate": 4500,
          "codec": "H264",
          "height": 1080,
          "protocol": "HLS",
          "quality": "SD",
          "video_frame_rate": 20,
          "width": 1920
        },
        {
          "PVC": "off",
          "bitrate": 4500,
          "codec": "H264",
          "height": 1080,
          "protocol": "HLS",
          "quality": "HD",
          "video_frame_rate": 20,
          "width": 1920
        }
      ]
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "参数校验失败"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
