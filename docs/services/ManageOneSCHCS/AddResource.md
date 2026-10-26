# AddResource

往应用中添加资源。（支持ecs,bms）（已废弃，请使用新接口：/application/v3.1/applications/{application_id}/add-resources）

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/application/v3.0/applications/{{application_id}}/add-resources`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS AddResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS AddResource --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS AddResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "5aa3a00b-bade-4473-b147-d73a6cfcb212"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
