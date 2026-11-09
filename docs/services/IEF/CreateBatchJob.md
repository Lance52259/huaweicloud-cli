# CreateBatchJob

创建批量处理作业。该API用于创建批量处理作业，当前支持：批量节点升级、批量应用部署、批量应用升级

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/productmgr/jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --job_name
    required    string    body    批量作业名称，允许输入小写字母，数字，中划线，不能以中划线开头或结尾，最大长度为26位
  --job_type
    required    string    body    批量作业类型，支持以下选项：
    - node_upgrade： 节点升级
    - deployment_deploy：应用部署
    - deployment_upgrade：应用升级
  --description
    optional    string    body    批量作业描述
  --job_content.target_type
    optional    string    body    批量作业对象类型，支持如下选项：
    - node：边缘节点
    - node_group：边缘节点组
    - deployment：边缘应用
  --job_content.targets.[N].extension_info.[N].key
    optional    string    body    属性名，可填：node_name
  --job_content.targets.[N].extension_info.[N].value
    optional    string    body    属性值
  --job_content.targets.[N].target_id
    optional    string    body    批量处理对象ID
  --job_content.task_data
    optional    string    body    批量作业内容，仅在批量应用部署和批量应用升级时需要填写，填入的内容为：使用json结构体编写的创建应用部署接口请求体deployment参数，并将其转换为字符串
  --tags.[N].key
    optional    string    body    节点属性的key值，长度取值范围为1~128， 仅允许大小写英文字母、数字、下划线、中划线
  --tags.[N].value
    optional    string    body    节点属性的value值，长度取值范围为1~256， 仅允许大小写英文字母、数字、下划线、中划线
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEF CreateBatchJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF CreateBatchJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "job_content": {
      "target_type": "string",
      "targets": [
        {
          "extension_info": [
            {
              "key": "string",
              "value": "string"
            }
          ],
          "target_id": "string"
        }
      ],
      "task_data": "string"
    },
    "job_name": "string",
    "job_type": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEF CreateBatchJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  job_id
    string    批量处理作业ID
  job_name
    string    批量处理作业名称
  created_at
    integer    批量处理作业创建时间戳
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_at": 1667218308,
  "job_id": "66273c66-f72e-4607-8769-3663d255fb83",
  "job_name": "aaa"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
