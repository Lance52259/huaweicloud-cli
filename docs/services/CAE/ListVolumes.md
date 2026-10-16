# ListVolumes

获取云存储列表。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cae/volumes`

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
  --resource_type
    required    string    query    资源类型，当前只支持“obs”和“sfs”。
```

## 请求示例

```bash
hcloud CAE ListVolumes --cli-profile=profileName --project_id=value --X-Environment-ID=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  api_version
    string    API版本，固定值“v1”，该值不可修改。
  kind
    string    API类型，固定值“Volume”，该值不可修改。
  items.[N].id
    string    云存储ID。
  items.[N].resource_info.{*}
    string    存储资源详情。
  items.[N].resource_name
    string    云存储名称。
  items.[N].resource_type
    string    资源类型，当前只支持“obs”和“sfs”。
  items.[N].resource_sub_type
    string    存储资源子类型。
  items.[N].access
    string    用户access key。
  items.[N].time
    string    创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"Volume\",\n  \"items\": [\n    {\n      \"id\": \"a061934d-52e3-4b36-aea7-6c51879f84c9\",\n      \"resource_name\": \"test\",\n      \"resource_sub_type\": \"parallel_file_system\",\n      \"resource_info\": {\n        \"capacity\": \"0.00MB\",\n        \"obsType\": \"STANDARD\",\n        \"region\": \"region\"\n      },\n      \"access\": \"xxx\",\n      \"time\": \"2023-02-08T09:31:39.858115Z\"\n    },\n    {\n      \"id\": \"bef119d0-c7d1-4b58-9794-8b74faf80a59\",\n      \"resource_name\": \"test-nacos\",\n      \"resource_sub_type\": \"object_bucket\",\n      \"resource_info\": {\n        \"capacity\": \"0.00MB\",\n        \"obsType\": \"STANDARD\",\n        \"region\": \"region\"\n      },\n      \"access\": \"xxx\",\n      \"time\": \"2023-02-08T09:31:49.232412Z\"\n    },\n    {\n      \"id\": \"ece8ebcd-3f1e-4175-98ea-369036acbfce\",\n      \"resource_name\": \"test-nginx\",\n      \"resource_sub_type\": \"parallel_file_system\",\n      \"resource_info\": {\n        \"capacity\": \"0.00MB\",\n        \"obsType\": \"STANDARD\",\n        \"region\": \"region\"\n      },\n      \"access\": \"xxx\",\n      \"time\": \"2023-02-15T03:24:08.146911Z\"\n    }\n  ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
