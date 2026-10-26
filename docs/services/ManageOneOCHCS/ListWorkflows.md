# ListWorkflows

查询编排列表接口。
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
- 请求方式：`POST /rest/moautoops/v1/workflows/workflow-types/{{workflowType}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workflowType
    required    string    path    编排类型。可取值为：
    * custom  （自定义编排）
    * builtin（内置编排）
    * all（所有编排）
  --executePolicy
    optional    string    body    执行策略。可取值为：
    * all
    * enable
    * disable
  --id
    optional    string    body    编排id，最大值64。
  --limit
    optional    integer    body    每页显示条数，最大值1000。
  --name
    optional    string    body    编排名称，最大值256。
  --offset
    optional    integer    body    分页起始记录数。
  --packageName
    optional    string    body    包名，最大长度128。
  --privilege
    optional    string    body    权限。可取值为：
    * view
    * operation
  --sceneType
    optional    string    body    场景类型，最大值64。
  --sort
    optional    string    body    排序字段。可取字段为： 
    * name 
    * updateTime
  --status
    optional    string    body    状态。可取值为：
    * all （所有）
    * publish （已发布）
    * develop （未发布）
  --systemScope
    optional    string    body    系统范围，最大长度64。
  --updateUser
    optional    string    body    修改人。最大长度64。
  --userIdentity
    optional    string    body    编排用户id。
  --version
    optional    integer    body    版本号。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ListWorkflows --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListWorkflows --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "executePolicy": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "packageName": "value",
    "privilege": "value",
    "sceneType": "value",
    "sort": "value",
    "status": "value",
    "systemScope": "value",
    "updateUser": "value",
    "userIdentity": "value",
    "version": 1
  },
  "path": {
    "workflowType": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ListWorkflows --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 1,
  "workflows": [
    {
      "id": "0F46116056654CFEB2496AFEC21D1B28",
      "name": "helloword_py",
      "status": "publish",
      "updateTime": 1535785658554
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
