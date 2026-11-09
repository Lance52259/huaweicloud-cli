# CreateProject

创建项目

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    项目名称
  --bucket_name
    optional    string    body    桶名, 仅气象支持该字段
  --description
    optional    string    body    项目描述
  --is_core
    optional    boolean    body    是否核心项目
  --is_new_bucket
    optional    boolean    body    是否新桶, 仅气象支持该字段
  --storage_tenant
    optional    string    body    **参数解释**：
    空间桶来源租户，TERMINATE表示最终租户桶。
    **约束限制**：
    不涉及
    **取值范围**：
    * TERMINATE： 最终租户桶。
    * RESOURCE： 资源租户桶。
    **默认取值**：
    TERMINATE
  --tags.[N]
    optional    array<string>    body    标签
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth CreateProject/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateProject/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bucket_name": "bucket-demo123",
    "description": "this is a demo project",
    "is_core": true,
    "is_new_bucket": true,
    "name": "demo-project",
    "storage_tenant": "RESOURCE",
    "tags": [
      {}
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
hcloud eiHealth CreateProject/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    项目id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "fce1376b-72f9-4d15-9f95-9b533cb96fda"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
