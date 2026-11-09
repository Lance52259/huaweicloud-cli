# CreateEnvironment

创建环境。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cae/environments`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Enterprise-Project-ID
    optional    string    header    企业项目ID。 
    - 创建环境时，环境会绑定企业项目ID。     
    - 最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。    
    - 该字段不传（或传为字符串“0”）时，则查询默认企业项目下的资源。
    
    > 关于企业项目ID的获取及企业项目特性的详细信息，请参见《[企业管理服务用户指南](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)》。
  --api_version
    required    string    body    API版本，固定值“v1”，该值不可修改。
  --kind
    required    string    body    API类型，固定值“Environment”，该值不可修改。
  --metadata.name
    required    string    body    环境名称。
  --metadata.annotations.{*}
    optional    string    body    创建环境请求体附加参数。
    - vpc_id：创建环境绑定的VPC的ID。
    - group_name：创建环境绑定的SWR组织的组织名称。
    - type：环境类型，当前仅支持exclusive类型。
    - subnet_id: 创建环境绑定的VPC子网的ID。
    - security_group_id：创建环境绑定的安全组的ID，可不填，不填由CAE后台自动创建。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CAE CreateEnvironment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CAE CreateEnvironment --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "api_version": "v1",
    "kind": "Environment",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "name": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CAE CreateEnvironment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"job_id\": \"xxx\" \n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
