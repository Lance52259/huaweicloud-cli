# ListDeployModels

查询已启用模型

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/workorder/v3.0/models/deploylist`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --app_id
    optional    string    query    应用ID
  --is_default
    optional    string    query    是否预置模型，1代表预置，0代表非预置
  --last_procdef_id
    optional    string    query    当前流程定义ID
  --limit
    optional    string    query    分页查询，每页查询数据条数的最大值，1~50 ，默认值：10。
  --model_name
    optional    string    query    模型名称
  --model_type_id
    optional    string    query    流程类型id
  --source
    optional    string    query    来源，workorder-工单模型
  --start
    optional    string    query    分页查询，起始值，0~999999999，默认值：0。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListDeployModels --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListDeployModels --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "app_id": "value",
    "is_default": "value",
    "last_procdef_id": "value",
    "limit": "value",
    "model_name": "value",
    "model_type_id": "value",
    "source": "value",
    "start": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListDeployModels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "deploy_models": [
    {
      "def_version": 1,
      "deplogyment_id": "sdfsf",
      "id": "sdfs89sdffj232-sdf-sfsdf",
      "model_type_id": "sd",
      "organization_id": "xsdfs",
      "proc_def_id": "sfsdf-sdf-232-sdfss"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
