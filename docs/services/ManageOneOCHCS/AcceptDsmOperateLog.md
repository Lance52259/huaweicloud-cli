# AcceptDsmOperateLog

只有对接DSM系统时，该接口可以使用

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99%|
|可用性| Tier 2|
|数据一致性|最终一致,不一致时长<1 分钟|
|吞吐量|60 次/分钟|
|TP50请求时延|200 ms|
|TP99.9请求时延|500 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/logaccessservice/v1/action/dsmoperatelog`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --DsmId
    required    string    body    只有对接中国移动服务时的DSM标识，调用《中国移动NFV分布式块存储管理接口规范》指标订阅接口时的返回值
  --FileUri
    required    string    body    存储集群的日志数据以tar.gz格式压缩保存，该参数反馈的是压缩文件Uri
  --MsgType
    required    string    body    值为dsmPmLogs，表示定期上报的日志数据
  --SrcType
    required    string    body    值为dsm
  --Version
    required    string    body    接口版本：1.0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS AcceptDsmOperateLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS AcceptDsmOperateLog --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "DsmId": "value",
    "FileUri": "value",
    "MsgType": "value",
    "SrcType": "value",
    "Version": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS AcceptDsmOperateLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
