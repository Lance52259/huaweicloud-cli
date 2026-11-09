# UpdateAppInfo

更新应用。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`PUT /v1/applications`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --create_type
    required    string    body    创建类型，template：部署模板创建
  --id
    required    string    body    应用id
  --is_draft
    required    boolean    body    是否为草稿
  --name
    required    string    body    应用名称
  --project_id
    required    string    body    项目id
  --agency_urn
    optional    string    body    委托URN
  --arrange_infos.[N].deploy_system
    optional    string    body    部署系统，deployTemplate：部署模板
  --arrange_infos.[N].id
    optional    string    body    部署任务id
  --arrange_infos.[N].operation_list.[N].code
    optional    string    body    下载地址
  --arrange_infos.[N].operation_list.[N].description
    optional    string    body    步骤描述
  --arrange_infos.[N].operation_list.[N].entrance
    optional    string    body    入口函数
  --arrange_infos.[N].operation_list.[N].id
    optional    string    body    步骤id
  --arrange_infos.[N].operation_list.[N].module_id
    optional    string    body    模块id
  --arrange_infos.[N].operation_list.[N].name
    optional    string    body    步骤名称
  --arrange_infos.[N].operation_list.[N].params
    optional    string    body    步骤详细定义
  --arrange_infos.[N].operation_list.[N].version
    optional    string    body    版本
  --arrange_infos.[N].template_id
    optional    string    body    部署模板实例id
  --description
    optional    string    body    描述
  --group_id
    optional    string    body    分组id
  --slave_cluster_id
    optional    string    body    自定义slave资源池id
  --slave_resource_type
    optional    string    body    资源池类型
  --timeout
    optional    integer    body    任务执行超时时间
  --trigger.artifact_source_system
    optional    string    body    当任务只允许流水线触发执行时，流水线传递的来源信息，当前只有CloudArtifact
  --trigger.artifact_type
    optional    string    body    当任务只允许流水线触发执行时，对应流水线源的制品仓库类型（generic、docker）
  --trigger.trigger_source
    optional    string    body    部署任务允许执行的场景。其中0：所有执行请求均可，1：只允许流水线触发
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsDeploy UpdateAppInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy UpdateAppInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_urn": "string",
    "arrange_infos": [
      {
        "deploy_system": "deployTemplate",
        "id": "string",
        "operation_list": [
          {
            "code": "string",
            "description": "string",
            "entrance": "string",
            "id": "string",
            "module_id": "string",
            "name": "string",
            "params": "string",
            "version": "string"
          }
        ],
        "template_id": "string"
      }
    ],
    "create_type": "template",
    "description": "string",
    "group_id": "string",
    "id": "42cf463ae2ab4c2e9825a8932874782f",
    "is_draft": true,
    "name": "templateTest",
    "project_id": "6039d4480efc4dddb178abff98719913",
    "slave_cluster_id": "9fee11a3722749598cd8468311e082d9",
    "slave_resource_type": "string",
    "timeout": 0,
    "trigger": {
      "artifact_source_system": "string",
      "artifact_type": "string",
      "trigger_source": "string"
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsDeploy UpdateAppInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  result.id
    string    创建的应用id
  result.name
    string    创建应用名称
  result.region
    string    应用所属区域
  result.arrange_infos.[N].id
    string    创建的部署任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "arrange_infos": [
      {
        "id": "e700f15965694253940502911220d76b"
      }
    ],
    "id": "e700f15965694253940502911220d76b",
    "name": "testApp",
    "region": "cn-north-7"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
