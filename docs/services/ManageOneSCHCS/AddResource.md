# AddResource

往应用中添加资源。（支持ecs,bms）（已废弃，请使用新接口：/application/v3.1/applications/{application_id}/add-resources）

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/application/v3.0/applications/{{application_id}}/add-resources`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --application_id
    required    string    path    应用ID。
  --resources.[N].resource_type
    required    string    body    资源类型（CLOUD_VM、CLOUD_BMS或者自定义资源类型，/rest/application/v3.0/application-configs查询）。
  --resources.[N].cloud_infra_id
    optional    string    body    资源池id。
  --resources.[N].cloud_resource_type
    optional    string    body    云资源类型。(对应资源中心cloud_resource_type，为资源类型小类)
  --resources.[N].environment_id
    optional    string    body    环境id。
  --resources.[N].ext_primary_key
    optional    string    body    资源唯一id。
  --resources.[N].id
    optional    string    body    资源实例ID。(cmdb资源id，和native_id参数只能传其中一个)
  --resources.[N].native_id
    optional    string    body    资源ID。(资源中心资源id，和id参数只能传其中一个)
  --resources.[N].region_id
    optional    string    body    区域id。
  --resources.[N].service_id
    optional    string    body    资源类型（ecs,vrmecs,hwsecs,bms 定制资源没有此属性）。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS AddResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS AddResource --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "resources": [
      {
        "cloud_infra_id": "value",
        "cloud_resource_type": "value",
        "environment_id": "value",
        "ext_primary_key": "value",
        "id": "value",
        "native_id": "value",
        "region_id": "value",
        "resource_type": "value",
        "service_id": "value"
      }
    ]
  },
  "path": {
    "application_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS AddResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "5aa3a00b-bade-4473-b147-d73a6cfcb212"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
