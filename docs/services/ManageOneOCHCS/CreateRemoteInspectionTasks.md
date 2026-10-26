# CreateRemoteInspectionTasks

创建远程巡检任务

  |SLA项|定义|
  |-----|-----|
  |请求成功率| ≥99%|
  |可用性|Tier 1|
  |数据一致性|最终一致，不一致时长<1min|
  |吞吐量|150 次/分钟|
  |TP50请求时延|500 ms|
  |TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /oc/fusioncare/v1/tasks`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --deviceId
    required    string    body    设备ID，获取参考“自动化运维”章节中“查询资源设备列表”接口，接口url为“/rest/moautoops/v1/resource-types/{resourceType}/devices”，具体值为响应示例中“devices” 中“id”。
  --items
    required    string    body    巡检项集合，值为json格式字符串，key为巡检项ID从FusionCare创建任务中获取，value为巡检脚本命令从FusionCare巡检包中获取巡检项对应的remoteCmd字段，例如：{\"1103\":\"preinspect_remote.sh\",\"1104\":\"preinspect_remote.sh\"}。
  --method
    required    string    body    脚本执行方式有2种：
    * python
    * shell
  --serviceName
    required    string    body    服务名称，从FusionCare系统管理中的巡检包管理获取，具体值为“分类”列。
  --version
    optional    string    body    版本信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS CreateRemoteInspectionTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS CreateRemoteInspectionTasks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "deviceId": "value",
    "items": "value",
    "method": "value",
    "serviceName": "value",
    "version": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS CreateRemoteInspectionTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "F68B65CF79A7397080DEFA90FCC2336C",
  "message": "success",
  "resultCode": "00000000"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
