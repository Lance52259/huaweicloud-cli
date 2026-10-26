# ShowSystemInfo

获取ManageOne SFTP接入信息。

  |SLA项|定义|
  |-----|-----|
  |请求成功率| ≥99%|
  |可用性|Tier 1|
  |数据一致性|最终一致，不一致时长<1min|
  |吞吐量|60 次/分钟|
  |TP50请求时延|500 ms|
  |TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /oc/fusioncare/v1/systems`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --requestType
    required    string    body    获取SFTP对接信息请求类型，类型为“GET”
  --requestURL
    required    string    body    获取SFTP对接信息请求接口，参数为“/rest/momaintenance/v1/configuration-infos”
  --requestUrlParam
    required    string    body    获取SFTP对接信息请求URL中参数，参数为“?type=AUTOOPSSFTP&version=1.0.0”
  --requestParam
    optional    object    body    获取SFTP对接信息请求体，参数为“{}”
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ShowSystemInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowSystemInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "requestParam": "value",
    "requestType": "value",
    "requestURL": "value",
    "requestUrlParam": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ShowSystemInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "targetIP": "xx.xx.xx.xx",
    "targetKey": "xx"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
