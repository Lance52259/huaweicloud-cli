# ShowComponent

获取组件详情。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cae/applications/{{application_id}}/components/{{component_id}}`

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

1. 执行 `hcloud CAE ShowComponent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CAE ShowComponent --skeleton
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
hcloud CAE ShowComponent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  api_version
    string    API版本，固定值“v1”，该值不可修改。
  kind
    string    API类型，固定值“Component”，该值不可修改。
  metadata.id
    string    组件ID。
  metadata.name
    string    组件名称。
  metadata.annotations.{*}
    string    组件附加属性。
    - log_group_id：LTS日志组的ID。
    - log_stream_id：LTS日志流的ID。
    - version：组件版本。
  metadata.created_at
    string    创建时间。
  metadata.updated_at
    string    更新时间。
  spec.runtime
    string    语言/运行时。
  spec.env_id
    string    环境ID。
  spec.replica
    integer    实例个数。
  spec.source.code.auth_name
    string    授权名称。
  spec.source.code.branch
    string    分支。
  spec.source.code.namespace
    string    命名空间，需填写命名空间的Base64编码。
  spec.source.type
    string    源类型。
  spec.source.sub_type
    string    源子类型。
    - 源类型为code时，子类型表示不同的代码仓库，如DevCloud（CodeArts）、GitLab、GitHub、Gitee、Bitbucket。
    - 源类型为softwarePackage时，子类型表示不同的软件包仓库，如BinObs、BinDevCloud（CodeArts软件发布库）。
  spec.source.url
    string    url地址。
    - 源类型为image时，url地址为镜像地址。
    - 源类型为code时，url地址为git地址。
    - 源类型为softwarePackage时，url地址为软件包地址。
  spec.build.archive.artifact_namespace
    string    产物纳管SWR组织。
  spec.build.parameters.{*}
    string    构建附加参数。
    - base_image：基础镜像地址。
    - build_cmd：自定义构建命令。
    - dockerfile_path：自定义dockerfile文件路径
    - dockerfile_content：自定义dockerfile内容
    - artifact_name: 针对java多模块构建，指定构建后运行的产物，以".jar"结尾。
  spec.resource_limit.cpu_limit
    string    cpu限额。
  spec.resource_limit.memory_limit
    string    内存限额。
  spec.access_info.[N].address
    string    访问地址。
  spec.access_info.[N].type
    string    访问方式类型。
  spec.image_url
    string    镜像地址。
  spec.available_replica
    integer    可用实例个数。
  spec.job_id
    string    任务ID。
  spec.build_id
    string    构建任务ID。
  spec.status
    string    组件状态。
  spec.build_log_id
    string    构建日志ID。
  spec.configuration_operation_id
    string    组件最新配置的操作ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"Component\",\n  \"metadata\": {\n    \"id\": \"b04980af-5f20-49ec-b499-79b5a4eb8a43\",\n    \"name\": \"test\",\n    \"annotations\": {\n      \"log_group_id\": \"96fe4c34-578a-4ea8-8e77-ee59bf8a0fd1\",\n      \"log_stream_id\": \"9c024ad2-5c80-45ee-8651-5f2bd89d3c7e\",\n      \"version\": \"1.0.0\"\n    },\n    \"created_at\": \"2023-03-03T03:32:10.040303Z\",\n    \"updated_at\": \"2023-03-03T03:32:10.040303Z\"\n  },\n  \"spec\": {\n    \"runtime\": \"Docker\",\n    \"env_id\": \"7eb2f920-e183-4d4e-9b9d-fffb875ae520\",\n    \"replica\": 1,\n    \"source\": {\n      \"type\": \"image\",\n      \"url\": \"nginx:stable-alpine-perl\"\n    },\n    \"resource_limit\": {\n      \"cpu_limit\": \"500m\",\n      \"memory_limit\": \"1Gi\"\n    },\n    \"image_url\": \"nginx:stable-alpine-perl\",\n    \"available_replica\": 1,\n    \"job_id\": \"c96c6907-5c69-4d72-bce0-03926a857b21\",\n    \"status\": \"running\"\n  }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
