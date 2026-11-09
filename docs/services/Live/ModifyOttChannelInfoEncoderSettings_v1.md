# ModifyOttChannelInfoEncoderSettings

修改频道转码模板信息。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/ott/channels/encorder-settings`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --app_name
    required    string    body    组名或应用名
  --domain
    required    string    body    频道推流域名
  --id
    required    string    body    频道ID。频道唯一标识，为必填项
  --encoder_settings.[N].template_id
    optional    string    body    转码模板ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Live ModifyOttChannelInfoEncoderSettings/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ModifyOttChannelInfoEncoderSettings/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_name": "live",
    "domain": "www.huaweiott.pushdomain.com",
    "encoder_settings": [
      {
        "template_id": "string"
      }
    ],
    "id": "channelId"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live ModifyOttChannelInfoEncoderSettings/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result_code
    string    错误码
  result_msg
    string    错误描述
  domain
    string    推流域名
  app_name
    string    组名或应用名，为必填项
  id
    string    频道ID。频道唯一标识，为必填项
  sources.[N].url
    string    RTMP推流地址
  sources.[N].bitrate
    integer    码率。
    
    单位：bps。取值范围：(0,104,857,600]（100Mbps）
  sources.[N].width
    integer    分辨率对应宽的值。取值范围：0 - 4096（4K）
  sources.[N].height
    integer    分辨率对应高的值。取值范围：0 - 2160（4K）
  sources.[N].enable_snapshot
    boolean    描述是否使用该流做截图
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_name": "ott",
  "domain": "push.testott.hls.com",
  "id": "test",
  "result_code": "LIVE.100000000",
  "result_msg": "SUCCESS"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "app_name": "ott",
  "domain": "push.testott.hls.com",
  "id": "test2",
  "result_code": "LIVE.103011019",
  "result_msg": "The resource to access is not exists"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
