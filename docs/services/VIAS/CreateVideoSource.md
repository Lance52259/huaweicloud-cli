# CreateVideoSource

创建视频源

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/source`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --access_type
    required    string    body    接入类型（cloud、edge）
  --type
    required    string    body    [类型:obs、vcn、url、restful、camera](tag:hc)[类型:obs、vcn、url、restful、camera、VIDEO_PLATFORM、VIDEO_IMAGE_DB、RTSP_STREAM](tag:hcs)
  --type_config
    required    string    body    视频源配置信息xml
    url形式：
    \<type>URL\</type>
    \<config>
    <URL_ADDRESS>\</URL_ADDRESS>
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
    \<HTTP_CHECK>\</HTTP_CHECK>
    \<URL>\</URL>
    <RTSP_URL>\</RTSP_URL>
    \</config>
    camera形式：
    \<type>CAMERA\</type>
    \<config>
    <EDGE_CAMERA_ID>\</EDGE_CAMERA_ID>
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
  --video_group_ids.[N]
    optional    array<string>    body    系统中所有的视频源分组，只能由小写英文字母(a~z)、数字(0~9)、中划线(-)、下划线(_)组成, 长度范围为[4, 36]
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VIAS CreateVideoSource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIAS CreateVideoSource --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "access_type": "string",
    "latitude": "string",
    "longitude": "string",
    "tag": [
      {}
    ],
    "type": "string",
    "type_config": "string",
    "video_group_ids": [
      {}
    ],
    "video_source_name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VIAS CreateVideoSource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  video_source_id
    string    视频源id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "video_source_id": "xxxxxxx-xxxxxxx-xxxxxxx-xxxxx-xxxxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
