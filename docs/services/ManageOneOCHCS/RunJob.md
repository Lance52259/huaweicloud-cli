# RunJob

操作作业。
|SLA项|定义|
|-----|-----|
|请求成功率| ≥99.9%|
|可用性|Tier 1|
|数据一致性|最终一致，不一致时长<1min|
|吞吐量|60次/分钟|
|TP50请求时延|500 ms|
|TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/moautoops/v1/jobs/{{jobId}}/action/{{jobAction}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --jobAction
    required    string    path    作业动作。可取值为：
    * execute-now  （执行）
    * start（启动）
    * stop（暂停）
  --jobId
    required    string    path    作业Id。最大长度64。
  --eventDetail
    optional    string    body    事件实例详情，JsonString格式，用于映射到作业输入参数。
  --eventInstanceId
    optional    string    body    事件实例ID。
  --eventType
    optional    string    body    触发事件类型，最大长度128。可取值为：
    * alarm：告警
  --regionIds.[N]
    optional    array<string>    body    Region id集合，填写region在资源管理（CMDB）中的resId，最大长度5000。
  --remark
    optional    string    body    备注，最大长度128。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS RunJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS RunJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "eventDetail": "value",
    "eventInstanceId": "value",
    "eventType": "value",
    "regionIds": [
      {}
    ],
    "remark": "value"
  },
  "path": {
    "jobAction": "value",
    "jobId": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS RunJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "0",
  "detail": {
    "jobHisId": "14837",
    "jobId": "5097676E5AB14F64A6BD1AA1510297D3"
  },
  "message": null,
  "status": "200"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
