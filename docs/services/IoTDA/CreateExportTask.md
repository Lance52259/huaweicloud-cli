# CreateExportTask

应用服务器可调用此接口创建资源导出任务。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/export-tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，建议携带该参数，在使用专业版时必须携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID，具体获取方式请参考[[查看实例详情](https://support.huaweicloud.com/usermanual-iothub/iot_01_0079.html#section1)](tag:hws) [[查看实例详情](https://support.huaweicloud.com/intl/zh-cn/usermanual-iothub/iot_01_0079.html#section1)](tag:hws_hk)。
  --Sp-Auth-Token
    optional    string    header    **参数说明**：Sp用户Token。通过调用IoBPS服务获取SP用户Token。
  --Stage-Auth-Token
    optional    string    header    **参数说明**：Stage用户的Token, 仅提供给IoStage服务使用。
  --resource_condition
    required    object    body    资源过滤条件，Json 格式，里面是(K,V)键值对，当resource_type为BatchTask时填写填写key为task_id，value为BatchTask的task_id(task_id从批量任务接口获得)。
  --resource_type
    required    string    body    导出源资源类型，支持批量任务导出类型BatchTask。
  --app_id
    optional    string    body    应用ID。此参数为非必选参数，用于兼容平台老用户存在多应用的场景。存在多应用的用户需要使用该接口时，必须携带该参数指定创建的规则归属到哪个应用下，否则接口会提示错误。如果用户存在多应用，同时又不想携带该参数，可以联系华为技术支持对用户数据做应用合并。
  --app_type
    optional    string    body    租户规则的生效范围，默认GLOBAL，取值如下：
    - GLOBAL：生效范围为租户级
    - APP：生效范围为应用级，如果类型为APP，需要携带app_id，如果不带，生效范围为defaultApp。
  --export_format
    optional    string    body    导出格式，目前仅支持xls格式,默认格式为xls.(注意下载的文件已使用zip打包，后缀为'.zip'，此处格式指的导出内容承载格式)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA CreateExportTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA CreateExportTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
    "app_type": "GLOBAL",
    "export_format": "xls",
    "resource_condition": {
      "task_id": "5f433ce0c24389024365fdfa"
    },
    "resource_type": "BatchTask"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA CreateExportTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  export_task_id
    string    导出任务唯一id。
  resource_type
    string    导出源资源类型，支持批量任务导出类型BatchTask。
  resource_condition
    object    资源过滤条件，Json格式，里面是(K,V)键值对，当resource_type为BatchTask时填写填写key为task_id，value为BatchTask的task_id(task_id从批量任务接口获得)。
  export_format
    string    导出格式，目前xls格式。
  status
    string    任务状态，状态分别有：Processing：执行中，Success：成功，Failed：失败。
  export_count
    integer    已导出的资源数量。
  progress
    integer    导出任务的执行进度，取值范围为1-100，当100表示进度为100%，任务完成。
  create_time
    string    在物联网平台创建产品的时间，格式：yyyy-MM-dd'T'HH:mm:ss.SSS'Z'，如2020-08-12T12:12:12.333Z。
  end_time
    string    导出任务的执行结束时间，格式：yyyy-MM-dd'T'HH:mm:ss.SSS'Z'，如2020-08-12T12:12:12.333Z。
  app_type
    string    租户规则的生效范围，默认GLOBAL，取值如下：
    - GLOBAL：生效范围为租户级
    - APP：生效范围为应用级，如果类型为APP，需要携带app_id，如果不带，生效范围为defaultApp。
  app_id
    string    应用ID。此参数为非必选参数，用于兼容平台老用户存在多应用的场景。存在多应用的用户需要使用该接口时，必须携带该参数指定创建的规则归属到哪个应用下，否则接口会提示错误。如果用户存在多应用，同时又不想携带该参数，可以联系华为技术支持对用户数据做应用合并。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "app_id": "string",
  "app_type": "string",
  "create_time": "2020-08-12T12:12:12.333Z",
  "end_time": "2020-08-12T12:12:12.333Z",
  "export_count": 10000,
  "export_format": "xls",
  "export_task_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
  "progress": "98,",
  "resource_condition": {
    "task_id": "32822e5744a45ede319d2c50"
  },
  "resource_type": "BatchTask",
  "status": "Processing"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
