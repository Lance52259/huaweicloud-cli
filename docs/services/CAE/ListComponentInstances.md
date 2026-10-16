# ListComponentInstances

获取组件实例列表。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cae/applications/{{application_id}}/components/{{component_id}}/instances`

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

1. 执行 `hcloud CAE ListComponentInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CAE ListComponentInstances --skeleton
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
hcloud CAE ListComponentInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  api_version
    string    API版本，固定值“v1”，该值不可修改。
  kind
    string    API类型，固定值“ComponentConfiguration”，该值不可修改。
  items.[N].id
    string    实例ID。
  items.[N].name
    string    实例名称。
  items.[N].status
    string    实例状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"ComponentInstance\",\n  \"items\": [\n    {\n      \"id\": \"d59a645b-730d-4a1a-951f-822a71dcdb9d\",\n      \"name\": \"test-image-5787bf845c-wzz99\",\n      \"status\": \"creating\"\n    }\n  ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
