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

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS RunJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS RunJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS RunJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
