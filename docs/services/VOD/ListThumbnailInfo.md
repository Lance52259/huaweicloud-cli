# ListThumbnailInfo

查询截图任务结果列表


- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/asset/thumbnails`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --asset_id
    optional    string    query    截图对应媒资id的截图，只支持单个媒资。
  --limit
    optional    integer    query    查询一页返回数。取值范围[1,100]，默认值：10。
  --offset
    optional    integer    query    查询偏移量。取值范围[0,20000]，默认值：0。
  --task_id
    optional    string    query    截图对应的任务id，只支持单个任务查询。
```

## 请求示例

1. 执行 `hcloud VOD ListThumbnailInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD ListThumbnailInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_id": "value",
    "limit": 1,
    "offset": 1,
    "task_id": "value"
  }
}
```

```bash
hcloud VOD ListThumbnailInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    截图结果总数
  thumbnails.[N].task_id
    string    截图任务
  thumbnails.[N].thumbnail_para.type
    string    截图类型。
    
    取值如下：
    - time：每次进行截图的间隔时间。
    - dots: 按照指定的时间点截图。
    - quantity： 按照指定张数，根据视频时长等分视频截图。
  thumbnails.[N].thumbnail_para.quantity
    integer    **type**取值为quantity时必填。 按照指定张数，根据视频时长等分视频截图。
    取值范围：[1,10]之间的整数。
  thumbnails.[N].thumbnail_para.quantity_time
    integer    **type**取值为quantity时选填。 按照指定时间间隔取指定张数截图。
    取值范围：[0,2147483647]之间的整数。
  thumbnails.[N].thumbnail_para.time
    integer    根据时间间隔采样时的时间间隔值。单位：秒。
    **type**取值为time时。
    默认值：12
    取值范围：[0,100]之间的整数。
  thumbnails.[N].thumbnail_para.dots.[N]
    array<integer>    **type**取值为dots时必填。指定时间截图时的时间点数组。
  thumbnails.[N].thumbnail_para.cover_position
    integer    该值表示指定第几张截图作为封面。
    
    默认值：1。
  thumbnails.[N].thumbnail_para.format
    integer    截图文件格式。
    
    取值如下：
    - 1：jpg。
    
    默认值：1 。
  thumbnails.[N].thumbnail_para.aspect_ratio
    integer    纵横比，图像缩放方式。
    
    取值如下：
    - 0：自适应（保持原有宽高比）。
    - 1：16:9。
    
    默认值：0。
  thumbnails.[N].thumbnail_para.max_length
    integer    截图最长边的尺寸。
    
    单位：像素。
    
    宽边尺寸按照该尺寸与原始视频像素等比缩放计算。
  thumbnails.[N].thumbnail_count
    integer    视频截图个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "thumbnails": [
    "string"
  ],
  "total": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
