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

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ManageOneOCHCS CreateRemoteInspectionTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS CreateRemoteInspectionTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneOCHCS CreateRemoteInspectionTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
