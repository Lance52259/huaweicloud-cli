# CreateVideoJob

该接口用于创建视频内容审核的作业。

- 云服务：VCM（VCM）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/services/video-moderation/tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --input.type
    required    string    body    视频数据的输入类型：
    
    obs：表示从华为云OBS中读取视频数据。
    url：表示从指定的URL地址中读取视频数据。
    edgecamera：表示从指定的边缘摄像头读取数据。
    vis：从视频接入服务中读取视频数据。
    edgerestful：表示从客户自定义的流媒体服务器读取数据。
    vcn ：表示从华为云VCN中读取视频数据。
  --name
    required    string    body    作业名称，只能由中文、字母（a～zA～Z）、数字（0～9）、中划线（-）、下划线（_）组成，长度范围为[1，100]。
  --service_version
    required    string    body    功能版本为“1.2”。
  --description
    optional    string    body    作业描述信息，最大长度为500字符长度。
  --input.data.[N].bucket
    optional    string    body    type为obs时输入参数
    
    OBS桶名称。
  --input.data.[N].certificate_check
    optional    boolean    body    type为edgerestful时输入参数
    
    true：算法侧需要对https请求进行证书校验。
    false：算法侧无需证书校验。
    默认值：false。
    平台侧仅对齐进行输入校验，不涉及业务逻辑。
  --input.data.[N].device_id
    optional    string    body    type为vcn时输入参数
    
    设备id号，符合正则表达式：^([0-9]{20}[#]{1}[a-zA-Z0-9]{32})|([0-9]{20}[#]{1}[0-9]{1,10}[#]{1}[a-zA-Z0-9]{32})$。
  --input.data.[N].id
    optional    string    body    type为edgecamera时输入参数
    
    边缘摄像头id。
  --input.data.[N].node_id
    optional    string    body    type为edgerestful或vcn时输入参数
    
    用于运行的边缘节点id, 下发边缘多任务作业时该字段不填写。
  --input.data.[N].path
    optional    string    body    type为obs时输入参数
    
    OBS桶内的路径，例如“output/c1.mp4”。
  --input.data.[N].rtsp_path_in_response
    optional    string    body    type为edgerestful时输入参数
    
    返回body体中edgerestful流地址的路径，不能以/开头。例如：data/url。
  --input.data.[N].stream_name
    optional    string    body    type为vis时输入参数
    
    视频接入服务中的视频流名称。
  --input.data.[N].url
    optional    string    body    type为url或edgerestful时输入参数
    
    type为url时表示视频数据的URL，目前支持OBS URL，且需要设置该URL对匿名用户可读权限。
    type为edgerestful时表示容器获取EDGERESTFUL流的rest请求。格式：http(s):ip:port/xxx。
  --input.vcn.ip
    optional    string    body    vcn服务器的IP地址。
  --input.vcn.password
    optional    string    body    vcn服务器与上述账号对应的密码。
  --input.vcn.port
    optional    string    body    vcn服务器的端口号。
  --input.vcn.username
    optional    string    body    vcn服务器的账号名。
  --output.dis.data_category
    optional    string    body    作业输出数据类别的列表，默认值为[]。有这个列表时，表示希望这个输出结果中存放dataCategory列表内的数据。
    取值范围为[FaceImage,OriginImage]。
    - FaceImage：表示发送人脸图。 - OriginImage：表示发送原始图。
  --output.dis.stream_name
    optional    string    body    DIS通道名。
  --output.hosting.check_obs_after_end_state
    optional    boolean    body    True表示校验obs。
  --output.hosting.obs.bucket
    optional    string    body    obs桶名称
  --output.hosting.obs.path
    optional    string    body    输出obs路径
  --output.hosting.result_json_overdue_at
    optional    string    body    托管文件result.json的过期日期，文件默认保存48小时。
    result.json文件生成且未过期时，会有这个字段。
  --output.localpath.data_category
    optional    string    body    作业输出数据类别的列表，默认值为[]。有这个列表时，表示希望这个输出结果中存放dataCategory列表内的数据。
    取值范围为[FaceImage,OriginImage]。
    - FaceImage：表示发送人脸图。 - OriginImage：表示发送原始图。
  --output.localpath.mount_source_path
    optional    string    body    挂载源路径，存放作业运行结果的路径，必须为linux路径，且最大长度为255，例如“/home”。
  --output.obs.bucket
    optional    string    body    存储结果文件的OBS桶名。
  --output.obs.path
    optional    string    body    结果文件的OBS桶内路径，例如“output/”。
  --output.webhook.data_category
    optional    string    body    作业输出数据类别的列表，默认值为[]。有这个列表时，表示希望这个输出结果中存放dataCategory列表内的数据。
    取值范围为[FaceImage,OriginImage]。
    - FaceImage：表示发送人脸图。 - OriginImage：表示发送原始图。
  --output.webhook.headers
    optional    string    body    header参数设置（键值均为用户设置）。
  --output.webhook.url
    optional    string    body    URL地址
  --service_config.common.categories
    optional    string    body    视频检测场景。
    
    politics：政治人物的检测。
    terrorism：暴恐元素的检测。
    porn：涉黄内容元素的检测。
    可通过配置上述场景，来完成对应场景元素的检测。
    
    说明：
    如需配置多个检测场景，则将多个场景名称使用英文半角逗号拼接。例如，"categories": "politics,terrorism,porn"
  --service_config.common.frame_interval
    optional    integer    body    截帧时间间隔，单位为秒/帧。
  --service_config.common.text_categories
    optional    string    body    语音或文字审核服务的检测场景，目前主要支持以下几种：
    
    politics：政治人物的检测。
    porn：涉黄内容元素的检测。
    ad：广告的检测。
    abuse：辱骂内容元素的检测。
    contraband：违禁品的检测
    flood：灌水内容元素的检测。
    当使用语音或文字检测服务时，这里应当设置出对应的场景。
    
    说明：
    如需配置多个检测场景，则将多个场景名称使用英文半角逗号拼接。例如，"text_categories": "politics,porn"。
  --service_config.common.upload
    optional    string    body    是否使用问题场景图片上传服务。
    
    true：使用
    false：不使用
    当不设置该参数或参数为空时，默认为不使用。
    
    当使用该服务时，必须设置obs输出目录，否则图片无法上传。问题图片会自动上传至输出路径/task_id目录下。
  --service_config.common.use_ocr
    optional    string    body    是否使用文字审核服务。
    
    true：使用
    false：不使用
    当不设置该参数或参数为空时，默认为不使用。
  --service_config.common.use_sis
    optional    string    body    是否使用语音审核服务。
    
    true：使用
    false：不使用
    当不设置该参数或参数为空时，默认为不使用。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VCM CreateVideoJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VCM CreateVideoJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "input": {
      "data": [
        {
          "bucket": "string",
          "certificate_check": true,
          "device_id": "string",
          "id": "string",
          "node_id": "string",
          "path": "string",
          "rtsp_path_in_response": "string",
          "stream_name": "string",
          "url": "string"
        }
      ],
      "type": "obs",
      "vcn": {
        "ip": "string",
        "password": "string",
        "port": "string",
        "username": "string"
      }
    },
    "name": "string",
    "output": {
      "dis": {
        "data_category": "string",
        "stream_name": "string"
      },
      "hosting": {
        "check_obs_after_end_state": true,
        "obs": {
          "bucket": "video-test",
          "path": "output/"
        },
        "result_json_overdue_at": "string"
      },
      "localpath": {
        "data_category": "string",
        "mount_source_path": "string"
      },
      "obs": {
        "bucket": "video-test",
        "path": "output/"
      },
      "webhook": {
        "data_category": "string",
        "headers": "string",
        "url": "string"
      }
    },
    "service_config": {
      "common": {
        "categories": "porn,politics",
        "frame_interval": "5",
        "text_categories": "abuse,porn",
        "upload": "false",
        "use_ocr": "false",
        "use_sis": "false"
      }
    },
    "service_version": "1.2"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VCM CreateVideoJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    作业ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "id": "5b91ba1e10404c35a2a0d328e5dcaeaa"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IVA.0003",
  "error_msg": "Request body is not a valid json object."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
