# ListEnvironments

获取环境列表。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cae/environments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Enterprise-Project-ID
    optional    string    header    企业项目ID。 
    - 创建环境时，环境会绑定企业项目ID。     
    - 最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。    
    - 该字段不传（或传为字符串“0”）时，则查询默认企业项目下的资源。
    
    > 关于企业项目ID的获取及企业项目特性的详细信息，请参见《[企业管理服务用户指南](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)》。
```

## 请求示例

```bash
hcloud CAE ListEnvironments --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  api_version
    string    API版本，固定值“v1”，该值不可修改。
  kind
    string    API类型，固定值“Environment”，该值不可修改。
  items.[N].id
    string    环境ID。
  items.[N].name
    string    环境名称。
  items.[N].job_id
    string    任务ID。
  items.[N].status
    string    环境状态。
  items.[N].annotations.{*}
    string    环境附加属性。
    - cluster_id：CCE集群ID。
    - enterprise_project_id：企业项目ID。
    - env_category: 环境种类，当前支持v1、v2，在授权云存储时，v1、v2种类环境有所不同。
    - group_name：主环境绑定的SWR组织名称。
    - inbound_eip_addr：负载均衡绑定EIP地址。
    - namespace：CCE集群命名空间。
    - public_elb_id：ELB ID，主环境绑定的负载均衡ID。
    - type：环境类型，当前仅支持exclusive类型。
    - vpc_id：主环境绑定的VPC ID。
  items.[N].created_at
    string    创建时间。
  items.[N].updated_at
    string    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"Environment\",\n  \"items\": [\n    {\n      \"id\": \"5d3d1e90-2f5d-4ef1-958b-3fc1ed0b0898\",\n      \"name\": \"test\",\n      \"version\": \"1.2.0\",\n      \"job_id\": \"15cbf4ff-e6a8-4504-a5e0-574b9c21493a\",\n      \"status\": \"finish\",\n      \"annotations\": {\n        \"cluster_id\": \"2177808d-a78e-11ed-be73-0255ac100b0a\",\n        \"enterprise_project_id\": \"0\",\n        \"env_category\": \"v2\",\n        \"group_name\": \"xxx\",\n        \"inbound_eip_addr\": \"100.xx.xx.xxx\",\n        \"namespace\": \"79c4xxxf5f3a4xxxda92601xxx64b1e8c-test\",\n        \"public_elb_id\": \"da9e107e-bd25-412f-9546-563ed11ae34c\",\n        \"type\": \"exclusive\",\n        \"vpc_id\": \"09902850-9454-4715-9764-018f0c3701fd\"\n      },\n      \"created_at\": \"2023-02-08T08:49:34.000737Z\",\n      \"updated_at\": \"2023-02-08T08:49:34.000737Z\"\n    }\n  ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
