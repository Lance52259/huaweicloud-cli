# UploadPlugin

该接口用将obs桶中的插件上传到集群中。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{projectId}}/clusters/{{clusterId}}/plugin/upload`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --clusterId
    required    string    path    指定待更改集群名称的集群ID。
  --projectId
    required    string    path    项目ID。获取方法请参见[获取项目ID和名称](css_03_0071.xml)。
  --bucketName
    required    string    body    obs桶名称。
  --pluginObject
    required    string    body    插件名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSS UploadPlugin/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UploadPlugin/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bucketName": "string",
    "pluginObject": "string"
  },
  "path": {
    "clusterId": "value",
    "projectId": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSS UploadPlugin/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
