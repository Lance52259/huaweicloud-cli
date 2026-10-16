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

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ManageOneOCHCS AcceptDsmOperateLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS AcceptDsmOperateLog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneOCHCS AcceptDsmOperateLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
