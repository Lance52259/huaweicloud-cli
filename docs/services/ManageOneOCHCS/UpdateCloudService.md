# UpdateCloudService

更新云服务部署信息

当云服务版本升级后调用该接口，刷新云服务部署信息

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|10 tps|
|TP50请求时延|1000 ms|
|TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/cmdb/v2/cloud-services/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    云服务标识，通过查询云服务信息接口获取该参数值
  --associatedCloudServiceIds.add.[N]
    optional    array<string>    body    待添加的关联云服务
  --associatedCloudServiceIds.delete.[N]
    optional    array<string>    body    待删除的关联云服务
  --extendInfos.add.[N].key
    optional    string    body    键
  --extendInfos.add.[N].remark
    optional    string    body    描述
  --extendInfos.add.[N].value
    optional    string    body    值
  --extendInfos.delete.[N]
    optional    array<string>    body    待删除的扩展参数名称
  --isLocal
    optional    boolean    body    是否本地
  --name
    optional    string    body    云服务名称
  --nodeIds.add.[N]
    optional    array<string>    body    待添加的部署节点ID列表
  --nodeIds.delete.[N]
    optional    array<string>    body    待删除的部署节点ID列表
  --systemLanguage
    optional    string    body    用户系统语言
  --timezone
    optional    string    body    云服务时区
  --version
    optional    string    body    云服务版本
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS UpdateCloudService --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS UpdateCloudService --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "associatedCloudServiceIds": {
      "add": [
        {}
      ],
      "delete": [
        {}
      ]
    },
    "extendInfos": {
      "add": [
        {
          "key": "value",
          "remark": "value",
          "value": "value"
        }
      ],
      "delete": [
        {}
      ]
    },
    "isLocal": true,
    "name": "value",
    "nodeIds": {
      "add": [
        {}
      ],
      "delete": [
        {}
      ]
    },
    "systemLanguage": "value",
    "timezone": "value",
    "version": "value"
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS UpdateCloudService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
