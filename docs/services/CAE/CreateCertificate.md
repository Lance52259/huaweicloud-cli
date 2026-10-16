# CreateCertificate

创建证书。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cae/certificates`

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
  --api_version
    required    string    body    API版本，固定值“v1”，该值不可修改。
  --kind
    required    string    body    API类型，固定值“Certificate”，该值不可修改。
  --metadata.name
    required    string    body    证书名称。
  --spec.crt
    required    string    body    证书内容。
  --spec.key
    required    string    body    私钥内容。
```

## 请求示例

1. 执行 `hcloud CAE CreateCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CAE CreateCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_version": "value",
    "kind": "value",
    "metadata": {
      "name": "value"
    },
    "spec": {
      "crt": "value",
      "key": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CAE CreateCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  api_version
    string    API版本，固定值“v1”，该值不可修改。
  kind
    string    API类型，固定值“Certificate”，该值不可修改。
  items.[N].metadata.id
    string    证书ID。
  items.[N].metadata.name
    string    证书名称。
  items.[N].spec.crt
    string    证书内容。
  items.[N].spec.key
    string    私钥内容。
  items.[N].spec.created_at
    string    创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"Certificate\",\n  \"items\": [\n    {\n      \"metadata\": {\n        \"id\": \"d66c5baf-3ab7-49da-92d6-a44aaad1997d\",\n        \"name\": \"test\"\n      },\n      \"spec\": {\n        \"crt\": \"xxx\",\n        \"key\": \"xxx\",\n        \"created_at\": \"2023-02-28T07:19:49.610098Z\"\n      }\n    }\n  ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
