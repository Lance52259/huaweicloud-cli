# ModifyProductStatus

更新产品状态，状态包含：上线、下线、发布、部分发布、取消发布、调整发布范围。
1. 云联邦HCS产品，在上线操作时，必须给所有审批项关联审批流程；
对于华为云云联邦、云联邦HCS产品，只能关联内部审批。
请求示例如下：
product/v3.0/products/{云联邦HCS产品的product_id}/action

{ 
  "action_type":"online",
  "process_ids":[
  {
          "action":"apply",
          "process_id":"审批流程id"
       },
       {
          "action":"delete",
           "process_id":"审批流程id"
       },
       {
           "action":"delay",
           "process_id":"审批流程id"
       }
   ]
 }

请求响应如下：
{
    "result": true
}

2. 产品发布时选择部分可见时，必须传可见范围的一级vdc_id集合
请求示例如下：
{ 
  "action_type":"partial_publish",
  "ids":["一级vdc_id","一级vdc_id"]
 }

请求响应如下：
{
    "result": true
}

3. 处于未发布、已发布、上线状态的产品修改发布范围
请求示例如下：
{ 
  "action_type":"modify_publish",
  "ids":["一级vdc_id","一级vdc_id"]
}

4. 发布带有审批流程的部分可见的产品
请求示例如下：
{
  "action_type": "partial_publish",
  "ids":["一级vdc_id"],
  "process_ids": [
      {
          "action": "apply",
          "process_id": "审批流程id"
      },
      {
          "action": "clone",
          "process_id": "审批流程id"
      }
  ]
}


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/product/v3.0/products/{{product_id}}/action`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    操作发生时的语言环境，中文是zh-cn，英文是en-us。
  --crs_local_version
    optional    string    header    云联邦HCS场景下本端版本。
  --product_id
    required    string    path    产品ID。
  --online_vdc_id
    optional    string    query    Online vdc id。
  --action_type
    optional    string    body    动作标识：上线、下线、发布、部分发布、取消发布、调整发布范围、发布上线、下线取消发布、部分发布上线、调整发布上线范围。
  --ids.[N]
    optional    array<string>    body    actionType为部分发布、调整发布范围、上线时指定上线的VDC ID列表。
  --process_ids.[N].action
    optional    string    body    使用产品的动作，包括：申请、克隆、变更、删除、软删除、还原、延期、快照、华为云服务全量审批、关机、开机、重启。
  --process_ids.[N].process_id
    optional    string    body    审批ID。
  --request_source
    optional    string    body    请求来源，用来标识调用接口的请求来源，ManageOne前端页面调用传入frontPage，此时不会更新process_ids
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ModifyProductStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyProductStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action_type": "value",
    "ids": [
      {}
    ],
    "process_ids": [
      {
        "action": "value",
        "process_id": "value"
      }
    ],
    "request_source": "value"
  },
  "path": {
    "product_id": "value"
  },
  "query": {
    "online_vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyProductStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": true
}
```

## 常见错误码

该云服务暂无内置错误码数据。
