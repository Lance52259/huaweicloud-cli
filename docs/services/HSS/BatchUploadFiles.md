# BatchUploadFiles

批量上传文件

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/common/files/batch-upload`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --files
    required    array<>    formData    **参数解释**:
    上传的文件，支持批量上传
    **约束限制**:
    上传文件需要与upload_type的类型对应
    **取值范围**:
    单文件支持最大1M，10个。
    **默认取值**:
    不涉及
  --upload_type
    required    string    formData    **参数解释**:
    上传文件类型
    **约束限制**:
    不涉及
    **取值范围**:
    - dockerfile：Dockerfile文件。如果所有文件上传成功，接口返回文件名称和文件ID列表，服务保存上传的文件。如果批量上传的文件中存在上传失败的文件，接口返回上传成功和失败的文件信息，所有文件都不会被服务保存。
    - k8s_yaml：k8s yaml文件。如果所有文件上传成功，接口返回文件名称和文件ID列表，服务保存上传的文件。如果批量上传的文件中存在上传失败的文件，接口返回上传成功和失败的文件信息，所有文件都不会被服务保存。
    - helm_charts：helm charts文件。如果所有文件上传成功，接口返回文件名称和文件ID列表，服务保存上传的文件。如果批量上传的文件中存在上传失败的文件，接口返回上传成功和失败的文件信息，所有文件都不会被服务保存。
    
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS BatchUploadFiles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS BatchUploadFiles --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "formData": {
    "files": [
      "value1"
    ],
    "upload_type": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS BatchUploadFiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success_file_info.[N].file_name
    string    **参数解释**:
    文件名称
    **取值范围**:
    字符长度1-512位
  success_file_info.[N].file_id
    string    **参数解释**:
    文件ID，服务对保存的文件生成的唯一ID
    **取值范围**:
    字符长度1-64位
  fail_file_info.[N].file_name
    string    **参数解释**:
    文件名称
    **取值范围**:
    字符长度1-512位
  fail_file_info.[N].fail_reason
    string    **参数解释**:
    失败原因
    **取值范围**:
    字符长度1-512位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "fail_file_info": [],
  "success_file_info": [
    {
      "file_id": "d8xxxx05-8xx5-4xx0-9xx6-c3dbxxxxxxac",
      "file_name": "Dockerfile"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
