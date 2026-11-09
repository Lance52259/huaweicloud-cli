# BatchAttachGeipSegmentInternetBandwidth

全域弹性公网IP段批量绑定全域公网带宽

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/global-eip-segments/batch-attach-internet-bandwidths`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  --global_eip_segments.[N].global_eip_segment_id
    required    string    body    全域弹性公网IP段的ID
  --global_eip_segments.[N].internet_bandwidth_id
    required    string    body    全域公网带宽的ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP BatchAttachGeipSegmentInternetBandwidth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP BatchAttachGeipSegmentInternetBandwidth --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "global_eip_segments": [
      {
        "global_eip_segment_id": "string",
        "internet_bandwidth_id": "string"
      }
    ]
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP BatchAttachGeipSegmentInternetBandwidth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    异步任务，返回的任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "e74448c3-0594-4619-a95d-337d945b4a5f"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
