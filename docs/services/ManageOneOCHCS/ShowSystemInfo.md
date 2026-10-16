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

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ManageOneOCHCS ShowSystemInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowSystemInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneOCHCS ShowSystemInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
