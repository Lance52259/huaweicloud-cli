# CreateDrugModel

创建模型

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/drug-models`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file.source
    required    string    body    模型数据文件来源
  --file.url
    required    string    body    文件URL，用户私有数据中心为项目路径、公共数据场景为obs地址
  --name
    required    string    body    模型名称，取值范围：[5,32]，允许大小写字母、数字、下划线(_)、中划线(-)和空格,只能以字母开头
  --type
    required    string    body    模型类型
  --base_model_id
    optional    string    body    基模型id
  --description
    optional    string    body    模型描述信息
  --file.eihealth_project_id
    optional    string    body    模型文件所在项目id，仅文件为数据中心时填写
  --shareable
    optional    boolean    body    是否打开组织共享
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth CreateDrugModel/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateDrugModel/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "base_model_id": "pangu-drug-model",
    "description": "description",
    "file": {
      "eihealth_project_id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
      "source": "public",
      "url": "project:/test/url.csv"
    },
    "name": "model_name",
    "shareable": true,
    "type": "binary"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth CreateDrugModel/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    模型id
  limit_concurrency
    integer    限制的并发量
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
  "limit_concurrency": 50
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
