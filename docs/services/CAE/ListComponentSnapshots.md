# ListComponentSnapshots

获取组件快照列表。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cae/applications/{{application_id}}/components/{{component_id}}/snapshots`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Environment-ID
    required    string    header    环境ID。     
    - 获取环境ID，通过《[云应用引擎API参考](https://support.huaweicloud.com/api-cae/ListEnvironments.html)》的“获取环境列表”章节获取环境信息。    
    - 请求响应成功后在响应体的items数组中的一个元素即为一个环境的信息，其中id字段即是环境ID。
  --X-Enterprise-Project-ID
    optional    string    header    企业项目ID。 
    - 创建环境时，环境会绑定企业项目ID。     
    - 最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。    
    - 该字段不传（或传为字符串“0”）时，则查询默认企业项目下的资源。
    
    > 关于企业项目ID的获取及企业项目特性的详细信息，请参见《[企业管理服务用户指南](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)》。
  --application_id
    required    string    path    应用ID。
  --component_id
    required    string    path    组件ID。
```

## 请求示例

1. 执行 `hcloud CAE ListComponentSnapshots --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CAE ListComponentSnapshots --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_id": "value",
    "component_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CAE ListComponentSnapshots --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  api_version
    string    API版本，固定值“v1”，该值不可修改。
  kind
    string    API类型，固定值“ComponentSnapshot”，该值不可修改。
  items.[N].component_id
    string    组件ID。
  items.[N].index
    integer    快照索引。
  items.[N].context.app_id
    string    应用ID。
  items.[N].context.available_replica
    integer    可用实例个数。
  items.[N].context.build
    string    组件构建信息。
  items.[N].context.build_id
    string    构建任务ID。
  items.[N].context.build_log_id
    string    构建日志ID。
  items.[N].context.env_id
    string    环境ID。
  items.[N].context.id
    string    组件ID。
  items.[N].context.image_url
    string    镜像地址。
  items.[N].context.job_id
    string    任务ID。
  items.[N].context.log_group_id
    string    LTS日志组的ID。
  items.[N].context.log_stream_id
    string    LTS日志流的ID
  items.[N].context.name
    string    组件名称。
  items.[N].context.operation
    string    组件操作。
  items.[N].context.operation_status
    string    组件操作状态。
  items.[N].context.replica
    integer    实例个数。
  items.[N].context.resource_limit
    string    组件规格。
  items.[N].context.runtime
    string    语言/运行时。
  items.[N].context.source
    string    组件源信息。
  items.[N].context.status
    string    组件状态。
  items.[N].context.version
    string    组件版本。
  items.[N].context.created_at
    string    创建时间。
  items.[N].context.updated_at
    string    更新时间。
  items.[N].created_at
    string    创建时间。
  items.[N].updated_at
    string    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"ComponentSnapshot\",\n  \"items\": [\n    {\n      \"component_id\": \"79229698-e2ec-47db-81df-599b59a9fc17\",\n      \"index\": 1,\n      \"context\": {\n        \"app_id\": \"d65fd1d7-9df8-424f-ba4d-44b1bb7cfc05\",\n        \"available_replica\": 1,\n        \"build\": \"{\\\"archive\\\":{\\\"artifact_namespace\\\":\\\"cae-test\\\"},\\\"parameters\\\":{\\\"base_image\\\":\\\"\\\"}}\",\n        \"env_id\": \"7eb2f920-e183-4d4e-9b9d-fffb875ae520\",\n        \"id\": \"79229698-e2ec-47db-81df-599b59a9fc17\",\n        \"image_url\": \"nginx:stable-alpine-perl\",\n        \"job_id\": \"4681ac3f-5771-4d98-97ad-9e25171b26b8\",\n        \"log_group_id\": \"96fe4c34-578a-4ea8-8e77-ee59bf8a0fd1\",\n        \"log_stream_id\": \"9c024ad2-5c80-45ee-8651-5f2bd89d3c7e\",\n        \"name\": \"test\",\n        \"operation\": \"deploy\",\n        \"operation_status\": \"started\",\n        \"replica\": 1,\n        \"resource_limit\": \"{\\\"cpu_limit\\\":\\\"500m\\\",\\\"memory_limit\\\":\\\"1Gi\\\"}\",\n        \"runtime\": \"Docker\",\n        \"source\": \"{\\\"type\\\":\\\"image\\\",\\\"url\\\":\\\"nginx:stable-alpine-perl\\\"}\",\n        \"status\": \"running\",\n        \"version\": \"1.0.0\",\n        \"created_at\": \"2023-02-27T06:22:46.812877Z\",\n        \"updated_at\": \"2023-02-27T06:22:46.812877Z\"\n      },\n      \"created_at\": \"2023-02-27T08:26:39.362226Z\",\n      \"updated_at\": \"2023-02-27T08:26:39.362226Z\"\n    }\n  ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
