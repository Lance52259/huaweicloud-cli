# ListWatermarkTemplate

查询水印模板

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/template/watermark`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --id
    optional    array<string>    query    水印模板配置id，一次最多10个。
  --page
    optional    integer    query    分页编号。
    
    默认为0。指定id时该参数无效。
  --size
    optional    integer    query    每页记录数。
    
    默认为10，范围[1,100]。指定id时该参数无效。
```

## 请求示例

1. 执行 `hcloud VOD ListWatermarkTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD ListWatermarkTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": [
      "value1"
    ],
    "page": 1,
    "size": 1
  }
}
```

```bash
hcloud VOD ListWatermarkTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  templates.[N].name
    string    水印模板名称。
  templates.[N].id
    string    水印模板配置id。
  templates.[N].status
    integer    启用状态。
    
    取值为：
    - 0：停用
    - 1：启用
  templates.[N].dx
    string    水印图片相对输出视频的水平偏移量。
    
    默认值是0。
  templates.[N].dy
    string    水印图片相对输出视频的垂直偏移量。
    
    默认值是0。
  templates.[N].position
    string    水印的位置。
  templates.[N].width
    string    水印图片宽。
  templates.[N].height
    string    水印图片高。
  templates.[N].create_time
    string    创建时间。
  templates.[N].image_url
    string    水印图片下载url。
  templates.[N].type
    string    水印图片格式类型。
  templates.[N].watermark_type
    string    水印类型，当前只支持Image（图片水印）。
  templates.[N].image_process
    string    type设置为Image时有效。
    
    目前包括：
    - Original：只做简单缩放，不做其他处理
    - Transparent：图片底色透明
    - Grayed：彩色图片变灰
  templates.[N].timeline_start
    string    水印开始时间，与"timeline_duration"配合使用。
    取值范围:[0, END)。"END"表示视频结束时间。
    单位:秒。
  templates.[N].timeline_duration
    string    水印持续时间，与"timeline_start"配合使用。
    取值范围:(0,END-开始时间]。"END"表示视频结束时间。
    单位:秒。
    默认:END。
  total
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "templates": [
    {
      "create_time": "20210204092325",
      "dx": "0.05",
      "dy": "0.05",
      "height": null,
      "id": "2305739f855413a84af9e6ad6ebb21be",
      "image_process": "TRANSPARENT",
      "image_url": "https://103-cn-north-4.cdn-vod.huaweicloud.com/05ab5cef408026f22f62c018de60cf2e/watermark/2305739f855413a84af9e6ad6ebb21be.png",
      "name": "test",
      "position": "TOPRIGHT",
      "status": 0,
      "timeline_duration": null,
      "timeline_start": null,
      "type": "PNG",
      "watermark_type": "IMAGE",
      "width": "0.12"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
